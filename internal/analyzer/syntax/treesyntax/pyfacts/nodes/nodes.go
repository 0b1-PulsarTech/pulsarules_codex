package nodes

import ts "github.com/odvcencio/gotreesitter"

func Named(node *ts.Node) []*ts.Node {
	children := make([]*ts.Node, 0, node.NamedChildCount())
	for idx := range node.NamedChildCount() {
		children = append(children, node.NamedChild(idx))
	}
	return children
}
