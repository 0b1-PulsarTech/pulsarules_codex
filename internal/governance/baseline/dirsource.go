package baseline

import (
	"io/fs"
	"os"
	"strings"
)

type DirSource struct {
	tree  fs.FS
	cache map[string][]string
}

func NewDirSource(root string, contents map[string][]byte) *DirSource {
	cache := make(map[string][]string, len(contents))
	for file, body := range contents {
		cache[file] = strings.Split(string(body), "\n")
	}
	return &DirSource{tree: os.DirFS(root), cache: cache}
}

func (src *DirSource) Line(file string, line int) string {
	if file == "" {
		return ""
	}
	lines, seen := src.cache[file]
	if !seen {
		body, err := fs.ReadFile(src.tree, file)
		if err == nil {
			lines = strings.Split(string(body), "\n")
		}
		src.cache[file] = lines
	}
	if line < 1 || line > len(lines) {
		return ""
	}
	return lines[line-1]
}
