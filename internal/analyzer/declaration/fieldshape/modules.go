package fieldshape

import (
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type moduleIndex struct {
	sources source.Provider
	known   map[string]string
}

func newModuleIndex(ctx *pass.Context) *moduleIndex {
	return &moduleIndex{sources: ctx.Sources, known: map[string]string{}}
}

func (index *moduleIndex) hasManifest(dir string, names []string) bool {
	return slices.ContainsFunc(names, func(name string) bool {
		_, found := index.sources.Read(path.Join(dir, name))
		return found
	})
}

func (index *moduleIndex) of(file string, lang language.ID) string {
	if index.sources == nil {
		return string(lang)
	}
	names := detect.Manifests(lang)
	var walked []string
	dir := path.Dir(file)
	root := ""
	for {
		key := dir + "\x00" + string(lang)
		if cached, seen := index.known[key]; seen {
			root = cached
			break
		}
		walked = append(walked, key)
		if index.hasManifest(dir, names) {
			root = dir
			break
		}
		if dir == "." || dir == "/" || dir == "" {
			break
		}
		dir = path.Dir(dir)
	}
	for _, key := range walked {
		index.known[key] = root
	}
	return string(lang) + "\x00" + root
}
