package rustfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *collector) record(kind string, node *ts.Node, at scope) {
	found := syntax.Function{
		Name: syntax.ClosureName, Kind: syntax.FuncClosure, Line: run.line(node),
		BodyStart: run.line(node), BodyEnd: run.endLine(node), Complexity: 1,
		Params: run.params(node.ChildByFieldName("parameters", run.lang)),
		Nested: kind == kindClosure && len(run.frames) > 0,
	}
	if body := node.ChildByFieldName("body", run.lang); body != nil {
		found.BodyStart, found.BodyEnd = run.line(body), run.endLine(body)
	}
	if kind == kindFunction {
		found.Name = run.text(node.ChildByFieldName(fieldName, run.lang))
		found.Kind, found.Class = syntax.FuncFunction, at.class
		if at.class != "" {
			found.Kind = syntax.FuncMethod
		}
	}
	run.out.Functions = append(run.out.Functions, found)
}

func (run *collector) recordSwallowed(node *ts.Node) {
	for idx := range node.ChildCount() {
		child := node.Child(idx)
		switch {
		case run.kindOf(child) == kindFunction:
			run.record(kindFunction, child, scope{})
		case node.IsError() && run.kindOf(child) == "fn":
			line := run.line(child)
			run.out.Functions = append(run.out.Functions, syntax.Function{
				Kind: syntax.FuncFunction, Line: line, BodyStart: line, BodyEnd: line,
				Complexity: 1,
			})
		}
		run.recordSwallowed(child)
	}
}

func (run *collector) typeName(node *ts.Node) string {
	if node != nil && run.kindOf(node) == "generic_type" {
		node = node.ChildByFieldName(fieldType, run.lang)
	}
	return run.text(node)
}
