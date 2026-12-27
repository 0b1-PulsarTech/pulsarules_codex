package clone

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type binding struct {
	literal, origin string
}

func bindingsOf(item pending, names []string, modules moduleIndex) string {
	file := item.file
	bound := importBindings(item)
	if len(bound) == 0 {
		return ""
	}
	seen := map[string]bool{}
	var pairs []string
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		for _, source := range bound[name] {
			pair := name + "=" + modules.resolve(file, source.literal)
			if source.origin != "" {
				pair += "#" + source.origin
			}
			pairs = append(pairs, pair)
		}
	}
	slices.Sort(pairs)
	// Two imports of one package bind its root name twice.
	return strings.Join(slices.Compact(pairs), ";")
}

func importBindings(item pending) map[string][]binding {
	file := item.file
	if file.Language == language.Go {
		return goBindings(file)
	}
	bound := map[string][]binding{}
	for _, imported := range slices.Concat(file.Imports, reachableImports(item)) {
		literal := cleanLiteral(imported.Literal)
		if imported.Prefix != "" && imported.Prefix != "_" {
			bound[imported.Prefix] = append(bound[imported.Prefix], binding{literal: literal})
		}
		for pair := range strings.FieldsSeq(imported.Binds) {
			local, origin, _ := strings.Cut(pair, "=")
			if origin == "" {
				// A plain Python import binds the root package, whatever submodule it loads.
				bound[local] = append(bound[local], binding{literal: local})
				continue
			}
			bound[local] = append(bound[local], binding{literal: literal, origin: origin})
		}
	}
	return bound
}

func reachableImports(item pending) []syntax.Import {
	var reached []syntax.Import
	for _, imported := range item.file.NestedImports {
		// A function reaches its own imports and those a module-level block runs.
		within := item.fn.Line <= imported.Line && imported.Line <= item.fn.BodyEnd
		if within || !insideFunction(item.file, syntax.Name{Line: imported.Line}) {
			reached = append(reached, imported)
		}
	}
	return reached
}

func goBindings(file *syntax.File) map[string][]binding {
	aliases := map[int]string{}
	for _, name := range file.Names {
		if name.Kind == syntax.NameImportAlias {
			aliases[name.Line] = name.Name
		}
	}
	bound := map[string][]binding{}
	for _, imported := range file.Imports {
		literal := cleanLiteral(imported.Literal)
		alias, ok := aliases[imported.Line]
		if !ok {
			alias = goImportName(literal)
		}
		if alias != "" && alias != "_" && alias != "." {
			bound[alias] = append(bound[alias], binding{literal: literal})
		}
	}
	return bound
}

func goImportName(literal string) string {
	name := path.Base(literal)
	if digits, ok := strings.CutPrefix(name, "v"); ok && digits != "" {
		numeric := true
		for idx := 0; idx < len(digits); idx++ {
			if digits[idx] < '0' || digits[idx] > '9' {
				numeric = false
				break
			}
		}
		if numeric {
			name = path.Base(path.Dir(literal))
		}
	}
	if idx := strings.IndexByte(name, '.'); idx >= 0 {
		name = name[:idx]
	}
	return name
}

func cleanLiteral(literal string) string {
	literal = strings.TrimSpace(literal)
	if len(literal) < 2 {
		return literal
	}
	first, last := literal[0], literal[len(literal)-1]
	if (first == '"' && last == '"') ||
		(first == '\'' && last == '\'') ||
		(first == '`' && last == '`') {
		return literal[1 : len(literal)-1]
	}
	return literal
}
