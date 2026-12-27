package pyfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"
)

func (run *collector) addNumber(node *ts.Node) {
	run.out.Numbers = append(run.out.Numbers, syntax.Number{
		Value: run.text(node), Func: run.currentFunction(), Line: run.line(node),
	})
}

func (run *collector) currentFunction() string {
	if len(run.frames) == 0 {
		return ""
	}
	return run.out.Functions[run.frames[len(run.frames)-1]].Name
}

func (run *collector) isConstant(node *ts.Node) bool {
	target := run.field(node, fieldLeft)
	return target != nil && run.kindOf(target) == kindIdentifier &&
		ascii.IsScreaming(run.text(target))
}

func (run *collector) isLogicValue(assignment *ts.Node) bool {
	value := run.field(assignment, fieldRight)
	return value != nil && (run.kindOf(value) == kindLambda || run.kindOf(value) == kindTernary)
}
