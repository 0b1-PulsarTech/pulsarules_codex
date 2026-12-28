package pyfacts

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/shapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"
)

func (run *collector) appendName(name string, kind syntax.NameKind, line int) *syntax.Name {
	run.out.Names = append(run.out.Names, syntax.Name{
		Name: name, Kind: kind, Line: line,
		Exported: !strings.HasPrefix(name, "_") && len(run.frames) == 0,
		Exempt:   name == "_",
	})
	return &run.out.Names[len(run.out.Names)-1]
}

func judge(name *syntax.Name, derived ...string) {
	name.Sibling, name.Judged = true, true
	name.TypeDerived = slices.ContainsFunc(derived, func(built string) bool {
		return built != "" && strings.EqualFold(name.Name, built)
	})
}

func (run *collector) addSignatureNames(
	who identity, line int, params []param, decorators []string,
) {
	run.addFunctionName(who, line, decorators)
	for _, item := range params {
		run.addParameterName(item)
	}
}

func (run *collector) addFunctionName(who identity, line int, decorators []string) {
	kind := syntax.NameMethod
	if who.kind == syntax.FuncFunction {
		kind = syntax.NameFunction
	}
	added := run.appendName(who.name, kind, line)
	added.Implicit = len(decorators) > 0
	judge(added)
}

func (run *collector) addParameterName(item param) {
	kind := syntax.NameParameter
	if item.isRecv {
		kind = syntax.NameReceiver
	}
	added := syntax.Name{Name: item.name, Kind: kind, Line: item.line, Exempt: item.isRecv}
	if item.isRecv {
		added.Sibling = true
	} else {
		judge(&added, item.typeName)
	}
	run.out.Names = append(run.out.Names, added)
}

func (run *collector) addType(node *ts.Node) {
	added := run.appendName(run.text(run.field(node, fieldName)), syntax.NameType, run.line(node))
	added.Interface = run.isInterface(node)
	added.Local = run.inClass(node)
	added.Implicit = hasImplicitDecorator(run.decorators(node))
	judge(added)
}

func hasImplicitDecorator(decorators []string) bool {
	for _, decorator := range decorators {
		text, _, _ := strings.Cut(decorator, "(")
		switch strings.TrimSpace(text) {
		case "dataclass", "dataclasses.dataclass", "total_ordering", "final",
			"runtime_checkable":
			continue
		}
		return true
	}
	return false
}

func (run *collector) addAssignment(node *ts.Node) {
	target := run.field(node, fieldLeft)
	if target == nil || run.kindOf(target) != kindIdentifier {
		return
	}
	name := run.text(target)
	kind := syntax.NameVariable
	if ascii.IsScreaming(name) && len(run.frames) == 0 {
		kind = syntax.NameConstant
	}
	added := run.appendName(name, kind, run.line(target))
	if value := run.field(node, fieldRight); value != nil && len(run.frames) == 0 &&
		run.kindOf(value) == "subscript" {
		added.Target = run.text(value)
	}
	if run.isClassField(node) && !ascii.IsScreaming(name) {
		return
	}
	judge(added, typeNameOf(run.text(run.field(node, fieldType))), run.builtType(node))
}

func (run *collector) addTypeAlias(node *ts.Node) {
	left, right := run.field(node, fieldLeft), run.field(node, fieldRight)
	if left == nil || right == nil {
		return
	}
	alias := run.appendName(run.text(left), syntax.NameType, run.line(node))
	// The naming rules never saw this statement, so the name stays out of them.
	alias.Exempt, alias.Target = true, run.text(right)
}

func (run *collector) isClassField(assignment *ts.Node) bool {
	statement := assignment.Parent()
	return run.inClass(assignment) || (statement != nil && run.inClass(statement))
}

func (run *collector) builtType(assignment *ts.Node) string {
	value := run.field(assignment, fieldRight)
	if value == nil || run.kindOf(value) != kindCall {
		return ""
	}
	return typeNameOf(run.text(run.field(value, fieldFunction)))
}

func typeNameOf(text string) string {
	generic, _, _ := strings.Cut(text, "[")
	return generic[strings.LastIndex(generic, ".")+1:]
}

func (run *collector) addLoopVariable(node *ts.Node) {
	target := run.field(node, fieldLeft)
	if target != nil && run.kindOf(target) == kindIdentifier {
		judge(run.appendName(run.text(target), syntax.NameLoopVariable, run.line(target)))
	}
}

func (run *collector) isInterface(class *ts.Node) bool {
	return shapes.IsInterface(run.lang, run.source, class)
}
