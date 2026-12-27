package clone

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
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
			if !insideFunction(file, name) {
				names[name.Name] = true
			}
		}
	}
}

func insideFunction(file *syntax.File, name syntax.Name) bool {
	return slices.ContainsFunc(file.Functions, func(fn syntax.Function) bool {
		// A function bound to a name starts on the line that declares the name.
		if fn.Name == name.Name || (fn.Anonymous && fn.Line == name.Line) {
			return false
		}
		return fn.Line <= name.Line && name.Line <= fn.BodyEnd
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
