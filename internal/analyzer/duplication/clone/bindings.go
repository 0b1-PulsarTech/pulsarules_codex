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

func bindingsOf(file *syntax.File, names []string, modules moduleIndex) string {
	bound := importBindings(file)
	if len(bound) == 0 {
		return ""
	}
	seen := map[string]bool{}
	var pairs []string
	for _, name := range names {
		source, ok := bound[name]
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		pair := name + "=" + modules.resolve(file, source.literal)
		if source.origin != "" {
			pair += "#" + source.origin
		}
		pairs = append(pairs, pair)
	}
	slices.Sort(pairs)
	return strings.Join(pairs, ";")
}

func importBindings(file *syntax.File) map[string]binding {
	if file.Language == language.Go {
		return goBindings(file)
	}
	bound := map[string]binding{}
	for _, imported := range file.Imports {
		literal := cleanLiteral(imported.Literal)
		if imported.Prefix != "" && imported.Prefix != "_" {
			bound[imported.Prefix] = binding{literal: literal}
		}
		for pair := range strings.FieldsSeq(imported.Binds) {
			local, origin, _ := strings.Cut(pair, "=")
			if origin == "" {
				// A plain Python import binds the root package, whatever submodule it loads.
				bound[local] = binding{literal: local}
				continue
			}
			bound[local] = binding{literal: literal, origin: origin}
		}
	}
	return bound
}

func goBindings(file *syntax.File) map[string]binding {
	aliases := map[int]string{}
	for _, name := range file.Names {
		if name.Kind == syntax.NameImportAlias {
			aliases[name.Line] = name.Name
		}
	}
	bound := map[string]binding{}
	for _, imported := range file.Imports {
		literal := cleanLiteral(imported.Literal)
		alias, ok := aliases[imported.Line]
		if !ok {
			alias = goImportName(literal)
		}
		if alias != "" && alias != "_" && alias != "." {
			bound[alias] = binding{literal: literal}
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
