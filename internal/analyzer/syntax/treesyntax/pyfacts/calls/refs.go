package calls

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/namechain"
)

func (run *scan) producedRefs(node *ts.Node) {
	const (
		kindKeyword = "keyword_argument"
		kindPair    = "pair"
	)
	switch node.Type(run.lang) {
	case "argument_list", "return_statement", "list", "tuple", "set", "expression_list":
		for idx := range node.NamedChildCount() {
			child := node.NamedChild(idx)
			if child.Type(run.lang) == kindKeyword {
				child = child.ChildByFieldName("value", run.lang)
			}
			run.ref(child)
		}
	case "assignment":
		run.ref(node.ChildByFieldName("right", run.lang))
	case kindPair:
		run.ref(node.ChildByFieldName("value", run.lang))
	}
}

func (run *scan) ref(expr *ts.Node) {
	expr = run.unparen(expr)
	if expr == nil {
		return
	}
	chain, ok := namechain.Of(expr, run.lang, run.source)
	if !ok {
		return
	}
	bound, found := run.bound[chain[0]]
	if !found || (bound.member == "" && len(chain) == 1) {
		return
	}
	name := strings.Join(chain[1:], ".")
	if bound.member != "" {
		name = strings.Join(append([]string{bound.member}, chain[1:]...), ".")
	}
	run.facts.Refs = append(run.facts.Refs, syntax.Ref{
		Line: run.line(expr), Package: bound.module, Name: name, Produced: true,
	})
}
