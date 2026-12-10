package gitexclude

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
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
		exclude: filepath.Join(gitDir, "info", "exclude"), prefix: prefix, top: repo.Root(),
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
		return rewriteBlock(current, entries)
	})
	if err != nil || path == "" {
		return "", err
	}
	return "excluded agent files from git: " + path, nil
}

func Remove(base string) (string, error) {
	path, err := updateExclude(base, func(repo repoPaths, current string) string {
		return rewriteBlock(current, stillInstalled(repo, blockEntries(current)))
	})
	if err != nil || path == "" {
		return "", err
	}
	return "removed agent file excludes from git: " + path, nil
}

func stillInstalled(repo repoPaths, entries []string) []string {
	// Only a definite not-exist drops an entry; any other stat error errs toward ignoring.
	return slices.DeleteFunc(slices.Clone(entries), func(entry string) bool {
		if !repo.ownsLine(entry) {
			return false
		}
		_, err := os.Stat(filepath.Join(repo.top, strings.TrimPrefix(literal(entry), "/")))
		return errors.Is(err, fs.ErrNotExist)
	})
}

func allowGlobs(top string) []glob.Pattern {
	raw, err := os.ReadFile(filepath.Join(top, ".pulsarules.yaml")) //nolint:gosec // fixed name
	if err != nil {
		return nil
	}
	var file struct {
		Analyzers map[string]struct {
			Params map[string][]string `yaml:"params"`
		} `yaml:"analyzers"`
	}
	if yaml.Unmarshal(raw, &file) != nil {
		return nil
	}
	var patterns []glob.Pattern
	for _, source := range file.Analyzers["agent-tooling-files"].Params["allow"] {
		if pattern, compileErr := glob.Compile(source); compileErr == nil {
			patterns = append(patterns, pattern)
		}
	}
	return patterns
}

func permitted(allow []glob.Pattern, rel string) bool {
	return slices.ContainsFunc(allow, func(pattern glob.Pattern) bool {
		return pattern.Match(rel) || pattern.Match(rel+"/x")
	})
}
