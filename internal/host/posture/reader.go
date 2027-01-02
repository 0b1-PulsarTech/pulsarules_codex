package posture

import (
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

type reader struct {
	text, home string
	// pending names the files that will carry the text once the plan is applied.
	pending map[string]bool
}

type source struct{ path, content string }

func (read reader) source(path string) (source, bool) {
	found, err := inspect(path)
	isPending := read.pending[ownedfile.FollowLinks(path)]
	// A file we cannot read does not reach the agent either.
	if (err != nil || !found.exists) && !isPending {
		return source{}, false
	}
	content := string(found.content)
	if isPending {
		content += "\n" + read.text
	}
	return source{path: path, content: content}, true
}

func (read reader) sources(paths ...string) []source {
	var found []source
	for _, path := range paths {
		if one, ok := read.source(path); ok {
			found = append(found, one)
		}
	}
	return found
}

func (read reader) carries(content string) bool {
	return strings.Contains(flat(content), flat(read.text))
}

func (read reader) carrier(own string, found []source) string {
	for _, one := range found {
		if ownedfile.FollowLinks(one.path) != ownedfile.FollowLinks(own) &&
			read.carries(one.content) {
			return one.path
		}
	}
	return ""
}

func flat(content string) string { return strings.Join(strings.Fields(content), " ") }

func (read reader) expand(path string) string {
	if rest, isHome := strings.CutPrefix(path, "~/"); isHome {
		return filepath.Join(read.home, rest)
	}
	return path
}

func frontmatter(content string) string {
	rest, isOpen := strings.CutPrefix(strings.ReplaceAll(content, "\r\n", "\n"), "---\n")
	head, _, isClosed := strings.Cut(rest, "\n---")
	if !isOpen || !isClosed {
		return ""
	}
	return "\n" + head + "\n"
}
