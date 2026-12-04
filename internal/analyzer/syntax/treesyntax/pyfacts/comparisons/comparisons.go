package comparisons

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapComparisons

type scan struct {
	lang   *ts.Language
	source []byte
	inner  map[uint32]bool
	found  []syntax.Comparison
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Comparison {
	run := &scan{lang: lang, source: source, inner: map[uint32]bool{}}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	if op := run.chainOperator(node); op != "" && !run.inner[node.StartByte()] {
		run.chain(node, op)
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) chainOperator(node *ts.Node) string {
	if node.Type(run.lang) != "boolean_operator" {
		return ""
	}
	return run.operator(node)
}

func (run *scan) operator(node *ts.Node) string {
	if op := node.ChildByFieldName("operator", run.lang); op != nil {
		return op.Text(run.source)
	}
	return ""
}

func (run *scan) chain(node *ts.Node, op string) {
	var operands []syntax.ComparedField
	for _, operand := range run.flatten(node, op) {
		if field, ok := run.comparedField(operand, op); ok {
			operands = append(operands, field)
		}
	}
	if len(operands) == 0 {
		return
	}
	run.found = append(run.found, syntax.Comparison{
		Line:     int(node.StartPoint().Row) + 1,
		Op:       op,
		Operands: operands,
	})
}

func (run *scan) flatten(node *ts.Node, op string) []*ts.Node {
	node = run.unwrap(node)
	if run.chainOperator(node) != op {
		return []*ts.Node{node}
	}
	run.inner[node.StartByte()] = true
	left := node.ChildByFieldName("left", run.lang)
	right := node.ChildByFieldName("right", run.lang)
	return append(run.flatten(left, op), run.flatten(right, op)...)
}

func (run *scan) unwrap(node *ts.Node) *ts.Node {
	for node.Type(run.lang) == "parenthesized_expression" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node
}
