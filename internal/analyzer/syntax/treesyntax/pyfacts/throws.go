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
	}
	run.out.Throws = append(run.out.Throws, throw)
}
