package loosedict

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func isPublic(file *syntax.File, fn syntax.Function) bool {
	if fn.Private || fn.Override || fn.Nested {
		return false
	}
	switch file.Language {
	case language.Go:
		return true
	case language.Python:
		return isReachable(fn) && isOpenName(fn.Name) && isOpenName(fn.Class)
	case language.Dart:
		return isReachable(fn) && !strings.HasPrefix(fn.Name, "_") &&
			!strings.HasPrefix(fn.Class, "_")
	}
	name := fn.Name
	if fn.Class != "" {
		name = fn.Class
	}
	return isReachable(fn) && slices.ContainsFunc(file.Names, func(declared syntax.Name) bool {
		return declared.Exported && declared.Name == name
	})
}

func isReachable(fn syntax.Function) bool {
	return fn.TopLevel || fn.Class != "" || fn.Kind == syntax.FuncConstructor
}

func isOpenName(name string) bool {
	return !strings.HasPrefix(name, "_") || strings.HasPrefix(name, "__")
}

func isSerializer(name string) bool {
	name = name[strings.LastIndex(name, ".")+1:]
	switch strings.ToLower(strings.ReplaceAll(name, "_", "")) {
	case "todict", "fromdict", "asdict", "tojson", "fromjson", "tomap", "frommap",
		"serialize", "deserialize", "modeldump", "modelvalidate":
		return true
	}
	words := identwords.SplitLiteralLower(name)
	if len(words) > 0 && words[len(words)-1] == "json" {
		return true
	}
	verbs := []string{"decode", "encode", "marshal", "unmarshal"}
	return slices.ContainsFunc(verbs, func(verb string) bool {
		if len(name) < len(verb) || !strings.EqualFold(name[:len(verb)], verb) {
			return false
		}
		rest := name[len(verb):]
		return rest == "" || rest[0] == '_' || rest[0] >= 'A' && rest[0] <= 'Z'
	})
}
