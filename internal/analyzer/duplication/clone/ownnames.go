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
		case syntax.NameType, syntax.NameFunction, syntax.NameConstant, syntax.NameVariable:
			if name.Name != "_" && !insideFunction(file, name) {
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

func outerNames(file *syntax.File, fn syntax.Function, names []string) []string {
	declared := map[string]bool{fn.Name: true}
	for _, name := range file.Names {
		if name.Line < fn.Line || name.Line > fn.BodyEnd {
			continue
		}
		switch name.Kind {
		case syntax.NameParameter, syntax.NameConstant, syntax.NameVariable,
			syntax.NameLoopVariable, syntax.NameCatchParameter, syntax.NameResult,
			syntax.NameSwitchBinding, syntax.NameTypeParam, syntax.NameFunction, syntax.NameType:
			declared[name.Name] = true
		}
	}
	return slices.DeleteFunc(names, func(name string) bool { return declared[name] })
}

func crossesOwn(names []string, own map[string]bool) bool {
	return slices.ContainsFunc(names, func(name string) bool { return own[name] })
}
