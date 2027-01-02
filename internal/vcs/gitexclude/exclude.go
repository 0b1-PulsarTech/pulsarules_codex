package gitexclude

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

const (
	excludeBegin = "# pulsarules_cli"
	excludeEnd   = "# end pulsarules_cli"
)

type Plan struct {
	Targets []string
	NoMCP   bool
}

func targetEntries(target string, plan Plan) []string {
	switch target {
	case "claude":
		entries := []string{".claude/", "AGENTS.md"}
		if !plan.NoMCP {
			entries = append(entries, ".mcp.json")
		}
		return entries
	case "codex":
		return []string{".codex/", ".agents/", "AGENTS.md"}
	case "opencode":
		return []string{".opencode/", "opencode.json", "AGENTS.md"}
	case "cursor":
		return []string{".cursor/"}
	case "agents":
		return []string{"AGENTS.md"}
	}
	return nil
}

type repoPaths struct {
	exclude, prefix, top string
	git                  *vcs.Repository
}

func locateRepo(base string) (repoPaths, bool) {
	if resolved, err := filepath.EvalSymlinks(base); err == nil {
		base = resolved
	}
	repo, err := vcs.Open(base)
	if err != nil {
		return repoPaths{}, false
	}
	gitDir, err := vcs.CommonDir(base)
	if err != nil {
		return repoPaths{}, false
	}
	rel, err := filepath.Rel(repo.Root(), base)
	if err != nil {
		return repoPaths{}, false
	}
	prefix := ""
	if rel != "." {
		prefix = filepath.ToSlash(rel) + "/"
	}
	return repoPaths{
		exclude: filepath.Join(
			gitDir,
			"info",
			"exclude",
		),
		prefix: prefix,
		top:    repo.Root(),
		git:    repo,
	}, true
}

func excludeLines(repo repoPaths, plan Plan) []string {
	allow := allowGlobs(repo.top)
	var lines []string
	seen := map[string]bool{}
	for _, target := range plan.Targets {
		for _, entry := range targetEntries(target, plan) {
			rel := repo.prefix + strings.TrimSuffix(entry, "/")
			if seen[rel] || permitted(allow, rel) {
				continue
			}
			seen[rel] = true
			lines = append(lines, pattern(repo.prefix+entry))
			if !strings.HasSuffix(entry, "/") {
				lines = append(lines, copyLines(repo.prefix+entry)...)
			}
		}
	}
	return lines
}

func updateExclude(base string, build func(repo repoPaths, current string) string) (string, error) {
	repo, ok := locateRepo(base)
	if !ok {
		return "", nil
	}
	return writeExclude(repo, func(current string) string { return build(repo, current) })
}

func writeExclude(repo repoPaths, build func(current string) string) (string, error) {
	current, err := os.ReadFile(repo.exclude)
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("read exclude: %w", err)
	}
	next := build(string(current))
	if next == string(current) {
		return "", nil
	}
	if err = os.MkdirAll(filepath.Dir(repo.exclude), disk.ModeDirPrivate); err != nil {
		return "", fmt.Errorf("create exclude dir: %w", err)
	}
	if err = os.WriteFile(repo.exclude, []byte(next), disk.ModeFilePrivate); err != nil {
		return "", fmt.Errorf("write exclude: %w", err)
	}
	return repo.exclude, nil
}

func Add(base string, plan Plan) (string, error) {
	path, err := updateExclude(base, func(repo repoPaths, current string) string {
		entries := dropCovered(mergeEntries(blockEntries(current), excludeLines(repo, plan)))
		return rewriteBlock(current, repo.withoutVersionedCopies(entries))
	})
	if err != nil || path == "" {
		return "", err
	}
	return "excluded agent files from git: " + path, nil
}

func Remove(base string) (string, error) {
	path, err := updateExclude(base, func(repo repoPaths, current string) string {
		kept := stillInstalled(repo, blockEntries(current))
		return rewriteBlock(current, withoutStrayCopies(kept))
	})
	if err != nil || path == "" {
		return "", err
	}
	return "removed agent file excludes from git: " + path, nil
}

func stillInstalled(repo repoPaths, entries []string) []string {
	// Only a definite not-exist drops an entry; any other stat error errs toward ignoring.
	return slices.DeleteFunc(slices.Clone(entries), func(entry string) bool {
		// A copy line follows the line of the file it copies.
		if _, isCopy := copiedLine(entry); isCopy || !repo.ownsLine(entry) {
			return false
		}
		_, err := os.Stat(filepath.Join(repo.top, strings.TrimPrefix(literal(entry), "/")))
		return errors.Is(err, fs.ErrNotExist)
	})
}
