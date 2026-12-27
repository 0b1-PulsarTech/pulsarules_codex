package clone

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type ownNames map[string]map[string]bool

func (own ownNames) add(file *syntax.File) {
	unit := unitOf(file)
	names := own[unit]
	if names == nil {
		names = map[string]bool{}
		own[unit] = names
	}
	for _, name := range file.Names {
		switch name.Kind {
		case syntax.NameType, syntax.NameFunction:
			names[name.Name] = true
		case syntax.NameConstant, syntax.NameVariable:
			if !insideFunction(file, name.Line) {
				names[name.Name] = true
			}
		}
	}
}

func insideFunction(file *syntax.File, line int) bool {
	return slices.ContainsFunc(file.Functions, func(fn syntax.Function) bool {
		return fn.Line <= line && line <= fn.BodyEnd
	})
}

func crossesOwn(names []string, self string, own map[string]bool) bool {
	if len(own) == 0 {
		return false
	}
	for _, name := range names {
		if name != self && own[name] {
			return true
		}
	}
	return false
}

func bindingsOf(file *syntax.File, names []string) string {
	aliases := aliasPaths(file)
	if len(aliases) == 0 {
		return ""
	}
	seen := map[string]bool{}
	var pairs []string
	for _, name := range names {
		literal, ok := aliases[name]
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		resolved := resolveImport(file.Path, file.Language, literal)
		pairs = append(pairs, name+"="+resolved)
	}
	slices.Sort(pairs)
	return strings.Join(pairs, ";")
}

func aliasPaths(file *syntax.File) map[string]string {
	aliases := map[string]string{}
	byLine := map[int][]string{}
	for _, name := range file.Names {
		if name.Kind == syntax.NameImportAlias {
			byLine[name.Line] = append(byLine[name.Line], name.Name)
		}
	}
	for _, imported := range file.Imports {
		literal := cleanLiteral(imported.Literal)
		if imported.Prefix != "" && imported.Prefix != "_" && imported.Prefix != "." {
			aliases[imported.Prefix] = literal
		}
		lineNames := byLine[imported.Line]
		for _, alias := range lineNames {
			if alias != "_" && alias != "." {
				aliases[alias] = literal
			}
		}
		addDefaultAlias(aliases, file.Language, literal, lineNames)
	}
	return aliases
}

func addDefaultAlias(
	aliases map[string]string, lang language.ID, literal string, lineNames []string,
) {
	switch lang {
	case language.Go:
		if len(lineNames) > 0 {
			return
		}
		if alias := goImportName(literal); alias != "" {
			aliases[alias] = literal
		}
	case language.Python:
		root, _, _ := strings.Cut(literal, ".")
		if root != "" {
			aliases[root] = literal
		}
	}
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

func resolveImport(filePath string, lang language.ID, literal string) string {
	if literal == "" || !isRelativeImport(lang, literal) {
		return literal
	}
	return path.Clean(path.Join(path.Dir(filePath), literal))
}

func isRelativeImport(lang language.ID, literal string) bool {
	if lang == language.Dart {
		return !strings.HasPrefix(literal, "dart:") &&
			!strings.HasPrefix(literal, "package:") &&
			!strings.HasPrefix(literal, "/")
	}
	return strings.HasPrefix(literal, ".")
}
