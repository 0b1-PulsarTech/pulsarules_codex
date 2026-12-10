package steer

import (
	"cmp"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

type cliCommands struct{ Symbol, Refs, Def string }

type Linked struct{ Root, Rel string }

func onPath(binary string) bool {
	_, err := exec.LookPath(binary)
	return err == nil
}

func (st *Steerer) which(binary string) bool {
	if st.deps.Which != nil {
		return st.deps.Which(binary)
	}
	return onPath(binary)
}

func (set Facts) Worktree(cwd, target string) (Linked, bool) {
	if set.Root == "" {
		return Linked{}, false
	}
	full := existingReal(joinUnder(joinUnder(set.Root, cwd), target))
	root := linkedRoot(full)
	project, err := filepath.EvalSymlinks(set.Root)
	if root == "" || err != nil || root == project {
		return Linked{}, false
	}
	if shared := commonDir(root); shared == "" || shared != commonDir(project) {
		return Linked{}, false
	}
	rel, err := filepath.Rel(root, full)
	if err != nil || set.Resolver().WalkSkips().SkipsPath(path.Join(filepath.ToSlash(rel), "x")) {
		return Linked{}, false
	}
	return Linked{Root: root, Rel: filepath.ToSlash(rel)}, true
}

func existingReal(name string) string {
	name = filepath.Clean(name)
	var rest []string
	for dir := name; ; dir = filepath.Dir(dir) {
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(append([]string{resolved}, rest...)...)
		}
		if filepath.Dir(dir) == dir {
			return name
		}
		rest = append([]string{filepath.Base(dir)}, rest...)
	}
}

func linkedRoot(full string) string {
	for dir := full; ; dir = filepath.Dir(dir) {
		stat, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil {
			if stat.Mode().IsRegular() && isWorktreeAdmin(gitDir(dir)) {
				return dir
			}
			return ""
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
	}
}

func isWorktreeAdmin(admin string) bool {
	return admin != "" && filepath.Base(filepath.Dir(admin)) == "worktrees"
}

func gitDir(root string) string {
	dotGit := filepath.Join(root, ".git")
	stat, err := os.Lstat(dotGit)
	if err != nil {
		return ""
	}
	if stat.IsDir() {
		return dotGit
	}
	raw, err := os.ReadFile(dotGit) //nolint:gosec // Only a search target's .git file.
	if err != nil {
		return ""
	}
	target, found := strings.CutPrefix(strings.TrimSpace(string(raw)), "gitdir:")
	if !found {
		return ""
	}
	return filepath.Clean(joinUnder(root, strings.TrimSpace(target)))
}

func commonDir(root string) string {
	admin := gitDir(root)
	if admin == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(admin, "commondir")) //nolint:gosec // Git admin file.
	if err == nil {
		admin = joinUnder(admin, strings.TrimSpace(string(raw)))
	}
	resolved, err := filepath.EvalSymlinks(admin)
	if err != nil {
		return ""
	}
	return resolved
}

func (st *Steerer) linkedWorktree(targets []string) string {
	for _, target := range targets {
		if linked, ok := st.deps.Env.Worktree("", target); ok {
			return linked.Root
		}
	}
	return ""
}

func cliFor(row Row, symbol string) (cliCommands, bool) {
	if row.CLI == "" {
		return cliCommands{}, false
	}
	return cliCommands{
		Symbol: row.CLI + " workspace_symbol " + cmp.Or(symbol, "<Pkg.Name>"),
		Refs:   row.CLI + " references <file>:<line>:<col>",
		Def:    row.CLI + " definition <file>:<line>:<col>",
	}, true
}
