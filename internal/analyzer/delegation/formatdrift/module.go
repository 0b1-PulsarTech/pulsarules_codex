package formatdrift

import (
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func findModule(files source.Provider, file string) (rel string, mod []byte) {
	rel, _, mod = nearestConfig(files, file, []string{"go.mod"}, nil)
	return rel, mod
}

func nearestConfig(
	files source.Provider, file string, names []string, accepts func(name string, text []byte) bool,
) (rel, name string, content []byte) {
	dir := path.Dir(file)
	for {
		for _, candidate := range names {
			text, ok := files.Read(path.Join(dir, candidate))
			if ok && (accepts == nil || accepts(candidate, text)) {
				return strings.TrimPrefix(file, dir+"/"), candidate, text
			}
		}
		if dir == "." || dir == "/" {
			return file, "", nil
		}
		dir = path.Dir(dir)
	}
}
