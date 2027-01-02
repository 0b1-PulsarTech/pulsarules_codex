package rustfacts

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *collector) count(kind string, node *ts.Node) {
	added := run.branches(kind, node)
	if added == 0 {
		return
	}
	for _, frame := range slices.Backward(run.frames) {
		found := &run.out.Functions[frame]
		found.Complexity += added
		if !found.Nested {
			return
		}
	}
}

func (run *collector) branches(kind string, node *ts.Node) int {
	switch kind {
	case "if_expression", "while_expression", "for_expression":
		return 1
	case "binary_expression":
		operator := node.ChildByFieldName("operator", run.lang)
		if text := run.text(operator); text == "&&" || text == "||" {
			return 1
		}
	case "let_chain":
		return run.tokens(node, "&&")
	case "let_declaration":
		return run.tokens(node, "else")
	case "match_arm":
		return run.armBranches(node.ChildByFieldName("pattern", run.lang))
	}
	return 0
}

func (run *collector) armBranches(pattern *ts.Node) int {
	if pattern == nil || pattern.ChildCount() == 0 {
		return 0
	}
	added := run.tokens(pattern, "if")
	if run.kindOf(pattern.Child(0)) != kindWildcard {
		added++
	}
	return added
}

func (run *collector) tokens(node *ts.Node, token string) int {
	found := 0
	for idx := range node.ChildCount() {
		if run.kindOf(node.Child(idx)) == token {
			found++
		}
	}
	return found
}
