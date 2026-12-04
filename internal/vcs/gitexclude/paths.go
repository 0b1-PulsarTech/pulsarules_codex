package gitexclude

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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
