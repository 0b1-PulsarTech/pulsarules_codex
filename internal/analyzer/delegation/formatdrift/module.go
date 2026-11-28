package formatdrift

import (
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func findModule(files source.Provider, file string) (rel string, mod []byte) {
	dir := path.Dir(file)
	for {
		name := path.Join(dir, "go.mod")
		if content, ok := files.Read(name); ok {
			return strings.TrimPrefix(file, dir+"/"), content
		}
		if dir == "." || dir == "/" {
			return file, nil
		}
		dir = path.Dir(dir)
	}
}
