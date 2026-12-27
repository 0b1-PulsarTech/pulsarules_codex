package clone

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type owner struct {
	unit   string
	inTest bool
}

type ownNames map[owner]map[string]bool

func (own ownNames) add(file *syntax.File) {
	key := owner{unit: unitOf(file), inTest: isGoTest(file)}
	names := own[key]
	if names == nil {
		names = map[string]bool{}
		own[key] = names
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
		if fn.Name == name.Name || (fn.Line == name.Line && isValuePart(file, fn)) {
			return false
		}
		return fn.Line <= name.Line && name.Line <= fn.BodyEnd
	})
}

func isValuePart(file *syntax.File, fn syntax.Function) bool {
	return fn.Anonymous || (file.Language != language.Go && !fn.TopLevel)
}

func outerNames(item pending, names []string, text string) []string {
	file, fn := item.file, item.fn
	declared := map[string]bool{fn.Name: true}
	for _, name := range file.Names {
		if name.Line < fn.Line || name.Line > fn.BodyEnd || isPlainAssignment(name) {
			continue
		}
		switch name.Kind {
		case syntax.NameParameter, syntax.NameConstant, syntax.NameVariable,
			syntax.NameLoopVariable, syntax.NameCatchParameter, syntax.NameResult,
			syntax.NameSwitchBinding, syntax.NameTypeParam, syntax.NameFunction, syntax.NameType:
			declared[name.Name] = true
		}
	}
	if file.Language == language.Python {
		for _, name := range globalNames(text) {
			delete(declared, name)
		}
	}
	return slices.DeleteFunc(names, func(name string) bool { return declared[name] })
}

func globalNames(text string) []string {
	var names []string
	for line := range strings.Lines(text) {
		if listed, ok := strings.CutPrefix(strings.TrimSpace(line), "global "); ok {
			for name := range strings.SplitSeq(listed, ",") {
				names = append(names, strings.TrimSpace(name))
			}
		}
	}
	return names
}

func isPlainAssignment(name syntax.Name) bool {
	return name.Kind == syntax.NameVariable && name.Exempt && name.Sibling
}

func (own ownNames) crossedBy(file *syntax.File, names []string) bool {
	unit := unitOf(file)
	production, tests := own[owner{unit: unit}], own[owner{unit: unit, inTest: true}]
	inTest := isGoTest(file)
	return slices.ContainsFunc(names, func(name string) bool {
		// Production code cannot reach a name that only the tests declare.
		return production[name] || (inTest && tests[name])
	})
}

func isGoTest(file *syntax.File) bool {
	return file.Language == language.Go && strings.HasSuffix(file.Path, "_test.go")
}
