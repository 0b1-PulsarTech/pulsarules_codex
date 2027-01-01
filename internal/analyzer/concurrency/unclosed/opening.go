package unclosed

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (vocab words) isOpening(file *syntax.File, hold syntax.Hold) bool {
	// A receiver is any variable, so an opening matches on the module it was imported from.
	switch {
	case hold.Package != "":
		return slices.Contains(vocab.opens, hold.Package+"."+hold.Name)
	case file.Language == language.Python:
		return isPythonBuiltin(file, hold)
	}
	return false
}

func isPythonBuiltin(file *syntax.File, hold syntax.Hold) bool {
	switch hold.Via {
	case "Path.open":
		return imports(file, "pathlib", "Path=Path")
	case "pathlib.Path.open":
		return imports(file, "pathlib", "pathlib=")
	}
	return hold.Name == "open" && hold.Receiver == "" && hold.Via == "" && !declares(file, "open")
}

func imports(file *syntax.File, module, bound string) bool {
	return slices.ContainsFunc(file.Imports, func(imported syntax.Import) bool {
		return imported.Literal == module && slices.Contains(strings.Fields(imported.Binds), bound)
	})
}

func declares(file *syntax.File, name string) bool {
	isNamed := func(declared syntax.Name) bool {
		return declared.Name == name && declared.Kind != syntax.NameMethod
	}
	isBound := func(imported syntax.Import) bool {
		// Only a star import names nothing, and it may bring the name in.
		if file.Language == language.Python && imported.Binds == "" &&
			imported.Literal != "__future__" {
			return true
		}
		return slices.ContainsFunc(strings.Fields(imported.Binds), func(bound string) bool {
			return strings.HasPrefix(bound, name+"=")
		})
	}
	return slices.ContainsFunc(file.Names, isNamed) ||
		slices.ContainsFunc(file.Imports, isBound)
}
