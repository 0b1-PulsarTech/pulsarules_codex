package gitexclude

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
)

func locateDir(dir string) (repoPaths, string, bool) {
	// The dir may not exist yet; the nearest existing ancestor finds the repository.
	ancestor, rest := dir, ""
	for {
		if _, err := os.Stat(ancestor); err == nil {
			break
		}
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return repoPaths{}, "", false
		}
		rest = filepath.ToSlash(filepath.Join(filepath.Base(ancestor), rest))
		ancestor = parent
	}
	repo, ok := locateRepo(ancestor)
	return repo, rest, ok
}

func (repo repoPaths) ownsLine(line string) bool {
	rel := strings.TrimSuffix(strings.TrimPrefix(literal(line), "/"), "/")
	rest, found := strings.CutPrefix(rel, repo.prefix)
	return found && !strings.Contains(rest, "/")
}

func pattern(rel string) string {
	var out strings.Builder
	out.WriteByte('/')
	for index, char := range rel {
		atStart := index == 0 || rel[index-1] == '/'
		if strings.ContainsRune(`\[]*?`, char) || (atStart && (char == '!' || char == '#')) {
			out.WriteByte('\\')
		}
		out.WriteRune(char)
	}
	line := out.String()
	if trimmed, found := strings.CutSuffix(line, " "); found {
		return trimmed + `\ `
	}
	return line
}

func literal(line string) string {
	var out strings.Builder
	escaped := false
	for _, char := range line {
		if char == '\\' && !escaped {
			escaped = true
			continue
		}
		escaped = false
		out.WriteRune(char)
	}
	return out.String()
}

func covered(block []string, line string) bool {
	return slices.ContainsFunc(block, func(entry string) bool {
		return entry != line && strings.HasSuffix(entry, "/") && strings.HasPrefix(line, entry)
	})
}

func dropCovered(entries []string) []string {
	return slices.DeleteFunc(slices.Clone(entries), func(line string) bool {
		return covered(entries, line)
	})
}

func AddPaths(dir string, entries ...string) error {
	repo, rest, ok := locateDir(dir)
	if !ok {
		return nil
	}
	if rest != "" {
		repo.prefix += rest + "/"
	}
	_, err := writeExclude(repo, func(current string) string {
		block := blockEntries(current)
		merged := slices.Clone(block)
		for _, entry := range entries {
			line := pattern(repo.prefix + strings.TrimPrefix(entry, "/"))
			// The self-ignoring .gitignore has no use when the exclude file does the work.
			if entry == ".gitignore" || covered(block, line) {
				continue
			}
			merged = mergeEntries(merged, []string{line})
		}
		return rewriteBlock(current, merged)
	})
	return err
}

func DropPaths(dir string, entries ...string) error {
	repo, rest, ok := locateDir(dir)
	if !ok {
		return nil
	}
	if rest != "" {
		repo.prefix += rest + "/"
	}
	_, err := writeExclude(repo, func(current string) string {
		gone := make([]string, 0, len(entries))
		for _, entry := range entries {
			gone = append(gone, pattern(repo.prefix+strings.TrimPrefix(entry, "/")))
		}
		kept := slices.DeleteFunc(blockEntries(current), func(line string) bool {
			return slices.Contains(gone, line)
		})
		return rewriteBlock(current, kept)
	})
	return err
}

func AgentFiles(base string) ([]string, error) {
	repo, _, ok := locateDir(base)
	if !ok {
		return nil, nil
	}
	current, err := os.ReadFile(repo.exclude)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read exclude: %w", err)
	}
	var files []string
	for _, line := range blockEntries(string(current)) {
		rel := strings.TrimPrefix(literal(line), "/")
		if path.Base(rel) == "AGENTS.md" && !strings.HasSuffix(rel, "/") {
			files = append(files, rel)
		}
	}
	return files, nil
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
