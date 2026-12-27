package selfpairs

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/namechain"
)

const Caps = syntax.CapSelfPairs

type scan struct {
	lang   *ts.Language
	source []byte
	found  []syntax.SelfPair
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.SelfPair {
	run := &scan{lang: lang, source: source}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	if node == nil {
		return
	}
	switch node.Type(run.lang) {
	case "comparison_operator":
		run.comparison(node)
	case "assignment":
		run.assignment(node)
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) comparison(node *ts.Node) {
	var operands []*ts.Node
	var operator []string
	for idx := range node.ChildCount() {
		child := node.Child(idx)
		if child.IsNamed() {
			switch child.Type(run.lang) {
			case "comment", "line_continuation":
				continue
			}
			operands = append(operands, child)
			continue
		}
		token := strings.Join(strings.Fields(child.Text(run.source)), " ")
		if token != "" {
			operator = append(operator, token)
		}
	}
	if len(operands) != 2 {
		return
	}
	op := strings.Join(operator, " ")
	switch op {
	case "==", "!=", "<", "<=", ">", ">=", "is", "is not":
	default:
		return
	}
	run.add(node, op, run.unwrap(operands[0]), run.unwrap(operands[1]))
}

func (run *scan) assignment(node *ts.Node) {
	if node.ChildByFieldName("type", run.lang) != nil {
		return
	}
	left := node.ChildByFieldName("left", run.lang)
	right := node.ChildByFieldName("right", run.lang)
	run.add(node, "=", run.unwrap(left), run.unwrap(right))
}

func (run *scan) add(node *ts.Node, op string, left, right *ts.Node) {
	leftChain, ok := namechain.Of(left, run.lang, run.source)
	if !ok {
		return
	}
	rightChain, ok := namechain.Of(right, run.lang, run.source)
	if !ok || !slices.Equal(leftChain, rightChain) {
		return
	}
	run.found = append(run.found, syntax.SelfPair{
		Line:  int(node.StartPoint().Row) + 1,
		Op:    op,
		Text:  strings.Join(leftChain, "."),
		Plain: len(leftChain) == 1 && run.inFunction(node),
	})
}

func (run *scan) inFunction(node *ts.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type(run.lang) {
		case "function_definition":
			return true
		case "class_definition", "module":
			return false
		}
	}
	return false
}

func (run *scan) unwrap(node *ts.Node) *ts.Node {
	for node != nil && node.Type(run.lang) == "parenthesized_expression" &&
		node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node
}
