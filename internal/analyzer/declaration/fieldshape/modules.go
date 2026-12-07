package fieldshape

import (
	"path"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type moduleIndex struct {
	sources source.Provider
	known   map[string]string
}

func newModuleIndex(ctx *pass.Context) *moduleIndex {
	return &moduleIndex{sources: ctx.Sources, known: map[string]string{}}
}

func manifestOf(lang language.ID) string {
	switch lang {
	case language.Go:
		return "go.mod"
	case language.Dart:
		return "pubspec.yaml"
	case language.Python:
		return "pyproject.toml"
	}
	return "package.json"
}

func (index *moduleIndex) of(file string, lang language.ID) string {
	if index.sources == nil {
		return string(lang)
	}
	manifest := manifestOf(lang)
	var walked []string
	dir := path.Dir(file)
	root := ""
	for {
		key := dir + "\x00" + manifest
		if cached, seen := index.known[key]; seen {
			root = cached
			break
		}
		walked = append(walked, key)
		if _, found := index.sources.Read(path.Join(dir, manifest)); found {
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
