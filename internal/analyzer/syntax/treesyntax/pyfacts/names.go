package pyfacts

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *collector) appendName(name string, kind syntax.NameKind, line int) {
	run.out.Names = append(run.out.Names, syntax.Name{
		Name: name, Kind: kind, Line: line,
		Exported: !strings.HasPrefix(name, "_") && len(run.frames) == 0,
		Exempt:   name == "_",
	})
}

func (run *collector) addSignatureNames(who identity, line int, params []param) {
	run.addFunctionName(who, line)
	for _, item := range params {
		run.addParameterName(item)
	}
}

func (run *collector) addFunctionName(who identity, line int) {
	kind := syntax.NameMethod
	if who.kind == syntax.FuncFunction {
		kind = syntax.NameFunction
	}
	run.appendName(who.name, kind, line)
}

func (run *collector) addParameterName(item param) {
	kind := syntax.NameParameter
	if item.isRecv {
		kind = syntax.NameReceiver
	}
	run.out.Names = append(run.out.Names, syntax.Name{
		Name: item.name, Kind: kind, Line: item.line, Exempt: item.isRecv,
	})
}

func (run *collector) addType(node *ts.Node) {
	run.appendName(run.text(run.field(node, fieldName)), syntax.NameType, run.line(node))
}

func (run *collector) addAssignment(node *ts.Node) {
	target := run.field(node, fieldLeft)
	if target == nil || run.kindOf(target) != kindIdentifier {
		return
	}
	name := run.text(target)
	kind := syntax.NameVariable
	if isScreaming(name) && len(run.frames) == 0 {
		kind = syntax.NameConstant
	}
	run.appendName(name, kind, run.line(target))
}

func (run *collector) addLoopVariable(node *ts.Node) {
	target := run.field(node, fieldLeft)
	if target != nil && run.kindOf(target) == kindIdentifier {
		run.appendName(run.text(target), syntax.NameLoopVariable, run.line(target))
	}
}
