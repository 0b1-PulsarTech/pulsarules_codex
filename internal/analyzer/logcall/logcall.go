package logcall

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Predicate func(syntax.Call) bool

func Any(file *syntax.File) (Predicate, bool) {
	switch file.Language {
	case language.Go:
		return newFileScan(file).isLogCall, true
	case language.Dart:
		return isDartLogCall, true
	case language.Python:
		return isPythonLogCall, true
	case language.TypeScript, language.JavaScript, language.Svelte:
		return isScriptLogCall, true
	}
	return nil, false
}

func Structured(file *syntax.File) (Predicate, bool) {
	switch file.Language {
	case language.Go:
		return newFileScan(file).isStructured, true
	case language.Dart:
		return isDartLogger, true
	case language.Python:
		return isPythonLogger, true
	case language.TypeScript, language.JavaScript, language.Svelte:
		return isScriptLogger, true
	}
	return nil, false
}
