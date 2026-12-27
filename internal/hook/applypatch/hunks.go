package applypatch

import (
	"path/filepath"
	"strings"
)

type Hunk struct{ Old, New string }

type hunkReader struct {
	hunks   map[string][]Hunk
	broken  map[string]bool
	moves   map[string]string
	path    string
	oldText []string
	newText []string
}

func parseHunks(patch string) map[string][]Hunk {
	reader := hunkReader{
		hunks: map[string][]Hunk{}, broken: map[string]bool{}, moves: map[string]string{},
	}
	for line := range strings.Lines(patch) {
		reader.read(strings.TrimRight(line, "\r\n"))
	}
	reader.flush()
	for path := range reader.broken {
		delete(reader.hunks, path)
	}
	for dest, source := range reader.moves {
		if found := reader.hunks[source]; len(found) > 0 {
			reader.hunks[dest] = append(reader.hunks[dest], found...)
		}
	}
	return reader.hunks
}

func (reader *hunkReader) read(line string) {
	if op, path := header(line); path != "" {
		if op == MoveTo {
			if reader.path != "" {
				reader.moves[path] = reader.path
			}
			return
		}
		reader.flush()
		reader.path = ""
		if op == Update {
			reader.path = path
		}
		return
	}
	if reader.path == "" {
		return
	}
	if strings.HasPrefix(line, "*** ") {
		reader.flush()
		return
	}
	if strings.HasPrefix(line, "@@") {
		reader.flush()
		return
	}
	reader.body(line)
}

func (reader *hunkReader) body(line string) {
	if line == "" {
		line = " "
	}
	text := line[1:]
	switch line[0] {
	case ' ':
		reader.oldText = append(reader.oldText, text)
		reader.newText = append(reader.newText, text)
	case '-':
		reader.oldText = append(reader.oldText, text)
	case '+':
		reader.newText = append(reader.newText, text)
	default:
		reader.broken[reader.path] = true
	}
}

func (reader *hunkReader) flush() {
	if reader.path != "" && len(reader.oldText) > 0 {
		reader.hunks[reader.path] = append(reader.hunks[reader.path], Hunk{
			Old: strings.Join(reader.oldText, "\n"), New: strings.Join(reader.newText, "\n"),
		})
	}
	reader.oldText, reader.newText = nil, nil
}

func Hunks(patch, cwd string) map[string][]Hunk {
	joined := map[string][]Hunk{}
	for path, found := range parseHunks(patch) {
		// Edits joins a relative path onto cwd the same way, so both key the same file alike.
		if !filepath.IsAbs(path) && cwd != "" {
			path = filepath.Join(cwd, path)
		}
		joined[path] = append(joined[path], found...)
	}
	return joined
}
