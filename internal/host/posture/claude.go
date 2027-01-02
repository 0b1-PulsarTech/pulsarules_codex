package posture

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/markdown"
)

func (read reader) claude(dir string, intent Intent) Step {
	own := filepath.Join(dir, "rules", ownName)
	var found []source
	if intent == IntentWrite {
		found = read.claudeMemory(dir)
	}
	return read.own(HostClaude, own, found, intent)
}

func (read reader) claudeMemory(dir string) []source {
	queue := read.sources(filepath.Join(dir, "CLAUDE.md"))
	for _, rule := range read.sources(rulesUnder(filepath.Join(dir, "rules"), nil)...) {
		// A rule with paths is loaded only beside those files.
		if !strings.Contains(frontmatter(rule.content), "\npaths:") {
			queue = append(queue, rule)
		}
	}
	// Claude Code 2.1.358 follows four imports in a row and drops the fifth.
	const maxImportDepth = 4
	seen := map[string]bool{}
	var loaded []source
	for depth := 0; depth <= maxImportDepth && len(queue) > 0; depth++ {
		var next []source
		for _, one := range queue {
			if seen[one.path] {
				continue
			}
			seen[one.path] = true
			// Claude Code strips HTML comments before the model sees the file.
			one.content = stripComments(one.content)
			loaded = append(loaded, one)
			next = append(next, read.sources(read.imports(one)...)...)
		}
		queue = next
	}
	return loaded
}

func rulesUnder(dir string, parents []string) []string {
	resolved, err := filepath.EvalSymlinks(dir)
	// A link back to a folder above would never end.
	if err != nil || slices.Contains(parents, resolved) {
		return nil
	}
	entries, _ := os.ReadDir(dir)
	var found []string
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if filepath.Ext(path) == ".md" {
			found = append(found, path)
			continue
		}
		if stat, statErr := os.Stat(path); statErr == nil && stat.IsDir() {
			found = append(found, rulesUnder(path, append(slices.Clip(parents), resolved))...)
		}
	}
	return found
}

func (read reader) imports(from source) []string {
	content := from.content
	code := markdown.CodeIn(".md", content)
	var found []string
	for at := range len(content) {
		startsWord := at == 0 || strings.IndexByte(" \t\r\n", content[at-1]) >= 0
		if content[at] == '@' && startsWord && !code.Possible(at) {
			found = append(found, read.beside(from.path, importPath(content[at+1:])))
		}
	}
	return found
}

func importPath(rest string) string {
	var path string
	for {
		end := strings.IndexAny(rest, " \t\r\n")
		if end < 0 {
			end = len(rest)
		}
		name, isEscaped := strings.CutSuffix(rest[:end], `\`)
		path += name
		if !isEscaped || end == len(rest) || rest[end] != ' ' {
			break
		}
		path, rest = path+" ", rest[end+1:]
	}
	path, _, _ = strings.Cut(path, "#")
	return strings.TrimRight(path, ".,;:!?)*")
}

func (read reader) beside(from, path string) string {
	path = read.expand(path)
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(filepath.Dir(from), path)
}

func stripComments(content string) string {
	var kept strings.Builder
	for {
		before, after, isOpen := strings.Cut(content, "<!--")
		kept.WriteString(before)
		if !isOpen {
			return kept.String()
		}
		_, rest, isClosed := strings.Cut(after, "-->")
		if !isClosed {
			kept.WriteString("<!--" + after)
			return kept.String()
		}
		content = rest
	}
}
