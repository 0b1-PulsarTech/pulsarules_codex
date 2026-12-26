package declarations

import ts "github.com/odvcencio/gotreesitter"

func (run *scan) rebound(node *ts.Node, found map[string]bool) {
	isGlobal := node.Type(run.lang) == "global_statement"
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if isGlobal {
			found[child.Text(run.source)] = true
			continue
		}
		run.rebound(child, found)
	}
}
