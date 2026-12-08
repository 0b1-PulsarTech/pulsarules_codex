package pyfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *collector) addThrow(node *ts.Node) {
	const kindCall, fieldFunction = "call", "function"
	throw := syntax.Throw{Line: run.line(node), Kind: syntax.ThrowRethrow}
	if node.NamedChildCount() > 0 {
		thrown := node.NamedChild(0)
		if run.kindOf(thrown) == kindCall {
			thrown = run.field(thrown, fieldFunction)
		}
		throw.Kind, throw.Type = syntax.ThrowRaise, run.text(thrown)
		throw.Chained = run.field(node, "cause") != nil
	}
	run.out.Throws = append(run.out.Throws, throw)
}

func (run *collector) addCatch(node *ts.Node) {
	caught := syntax.Catch{Line: run.line(node)}
	var named *ts.Node
	if node.NamedChildCount() > 0 {
		named = node.NamedChild(0)
	}
	if named != nil && run.kindOf(named) == "as_pattern" && named.NamedChildCount() > 0 {
		named = named.NamedChild(0)
	}
	if named != nil && (run.kindOf(named) == kindIdentifier || run.kindOf(named) == "attribute") {
		caught.Type = run.text(named)
	}
	run.out.Catches = append(run.out.Catches, caught)
}
