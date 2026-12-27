package clone

import (
	"path"
	"strings"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/importresolve"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type moduleIndex func() importresolve.Index

func newModuleIndex(sources source.Provider) moduleIndex {
	return sync.OnceValue(func() importresolve.Index {
		var paths []string
		sources.Walk(func(file, _ string) bool {
			paths = append(paths, file)
			return true
		})
		return importresolve.New(paths, sources.Read)
	})
}

func (modules moduleIndex) resolve(file *syntax.File, literal string) string {
	switch {
	case literal == "" || file.Language == language.Go:
		return literal
	case file.Language == language.Dart:
		return resolveDart(file.Path, literal)
	}
	if found, ok := modules().Resolve(file.Path, file.Language, literal); ok {
		return found
	}
	if file.Language == language.Python {
		if stem, isRelative := importresolve.PythonRelative(file.Path, literal); isRelative {
			return stem
		}
		return literal
	}
	if strings.HasPrefix(literal, ".") {
		return path.Join(path.Dir(file.Path), literal)
	}
	return literal
}

func resolveDart(file, literal string) string {
	if strings.HasPrefix(literal, "dart:") || strings.HasPrefix(literal, "package:") ||
		strings.HasPrefix(literal, "/") {
		return literal
	}
	return path.Join(path.Dir(file), literal)
}
