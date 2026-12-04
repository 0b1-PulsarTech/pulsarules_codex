package signatures

import ts "github.com/odvcencio/gotreesitter"

func (run *scan) isComprehension(node *ts.Node) bool {
	switch node.Type(run.lang) {
	case "list_comprehension", "set_comprehension", "dictionary_comprehension",
		"generator_expression":
		return true
	}
	return false
}

func (run *scan) comprehensionReads(node *ts.Node, name string) ([]int, bool) {
	const kindClause = "for_in_clause"
	var first *ts.Node
	isShadowed := false
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(run.lang) != kindClause {
			continue
		}
		if first == nil {
			first = child
		}
		target := child.ChildByFieldName("left", run.lang)
		isShadowed = isShadowed || (target != nil && run.mentions(target, name))
	}
	if !isShadowed || first == nil {
		return nil, false
	}
	source := first.ChildByFieldName("right", run.lang)
	if source == nil {
		return nil, true
	}
	return run.nodeReads(source, name), true
}

func (run *scan) mentions(node *ts.Node, name string) bool {
	if node.Type(run.lang) == "identifier" {
		return node.Text(run.source) == name
	}
	for idx := range node.NamedChildCount() {
		if run.mentions(node.NamedChild(idx), name) {
			return true
		}
	}
	return false
}
