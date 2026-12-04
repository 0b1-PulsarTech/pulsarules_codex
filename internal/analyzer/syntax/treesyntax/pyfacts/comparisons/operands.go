package comparisons

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) comparedField(operand *ts.Node, chainOp string) (syntax.ComparedField, bool) {
	const kindComparison = "comparison_operator"
	if operand.Type(run.lang) != kindComparison || operand.NamedChildCount() != 2 {
		return syntax.ComparedField{}, false
	}
	op := operand.Child(1).Text(run.source)
	isAnd := chainOp == "and"
	if isAnd && op != "==" || !isAnd && op != "!=" {
		return syntax.ComparedField{}, false
	}
	left, right := run.unwrap(operand.NamedChild(0)), run.unwrap(operand.NamedChild(1))
	if run.isZero(left) || run.isZero(right) {
		return syntax.ComparedField{}, false
	}
	if run.isAttribute(left) {
		return run.field(left), true
	}
	if run.isLiteral(left) && run.isAttribute(right) {
		return run.field(right), true
	}
	return syntax.ComparedField{}, false
}

func (run *scan) isAttribute(node *ts.Node) bool { return node.Type(run.lang) == "attribute" }

func (run *scan) field(node *ts.Node) syntax.ComparedField {
	return syntax.ComparedField{
		Root:  run.unwrap(node.ChildByFieldName("object", run.lang)).Text(run.source),
		Field: node.ChildByFieldName("attribute", run.lang).Text(run.source),
	}
}

func (run *scan) isLiteral(node *ts.Node) bool {
	switch node.Type(run.lang) {
	case "integer", "float", "string", "true", "false", "none":
		return true
	}
	return false
}

func (run *scan) isZero(node *ts.Node) bool {
	switch node.Type(run.lang) {
	case "none", "false":
		return true
	case "integer", "string":
		text := node.Text(run.source)
		return text == "0" || strings.Trim(text, "\"'") == ""
	}
	return false
}
