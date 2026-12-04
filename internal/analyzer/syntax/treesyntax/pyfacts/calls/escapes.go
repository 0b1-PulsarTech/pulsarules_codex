package calls

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) escapes(node *ts.Node) {
	const kindPair = "pair"
	switch node.Type(run.lang) {
	case "return_statement", "yield", "await", "list", "tuple", "set", "expression_list":
		for idx := range node.NamedChildCount() {
			run.escape(node.NamedChild(idx))
		}
	case "assignment":
		run.escape(node.ChildByFieldName("right", run.lang))
	case kindPair:
		run.escape(node.ChildByFieldName("value", run.lang))
	}
}

func (run *scan) escape(expr *ts.Node) {
	if expr == nil || (expr.Type(run.lang) != kindIdent && expr.Type(run.lang) != kindAttribute) {
		return
	}
	run.facts.Escapes = append(run.facts.Escapes, syntax.Escape{
		Line: run.line(expr), Name: run.text(expr),
	})
}

func (run *scan) targets(call *ts.Node) []string {
	const (
		kindPattern = "pattern_list"
		kindTuple   = "tuple_pattern"
	)
	parent := call.Parent()
	if parent == nil || parent.Type(run.lang) != "assignment" {
		return nil
	}
	left := parent.ChildByFieldName("left", run.lang)
	right := parent.ChildByFieldName("right", run.lang)
	if left == nil || right == nil || right.StartByte() != call.StartByte() ||
		right.EndByte() != call.EndByte() {
		return nil
	}
	if kind := left.Type(run.lang); kind != kindPattern && kind != kindTuple {
		return nil
	}
	var names []string
	for idx := range left.NamedChildCount() {
		if child := left.NamedChild(idx); child.Type(run.lang) == kindIdent {
			names = append(names, run.text(child))
		}
	}
	return names
}
