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
	case file.Language == language.Dart:
		return slices.Contains(vocab.opens, hold.Name) && isDartFile(hold)
	case hold.Package != "":
		return slices.Contains(vocab.opens, hold.Package+"."+hold.Name)
	case file.Language == language.Python:
		return isPythonBuiltin(file, hold)
	case hold.Receiver != "" && required(file, hold.Receiver) != "":
		return slices.Contains(vocab.opens, required(file, hold.Receiver)+"."+hold.Name)
	case hold.Receiver == "Deno":
		return slices.Contains(vocab.opens, "Deno."+hold.Name) && !declares(file, "Deno")
	}
	return false
}

func required(file *syntax.File, local string) string {
	for _, call := range file.Calls {
		if call.Name == "require" && call.Receiver == "" && call.Assign == local &&
			len(call.Args) == 1 {
			return call.Args[0].Str
		}
	}
	return ""
}

func isDartFile(hold syntax.Hold) bool {
	name := hold.Receiver[strings.LastIndex(hold.Receiver, ".")+1:]
	if name == "file" || strings.HasSuffix(name, "File") || strings.HasSuffix(name, "_file") {
		return true
	}
	class := strings.TrimSuffix(hold.Via, "."+hold.Name)
	return class == "File" || strings.HasSuffix(class, ".File")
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
