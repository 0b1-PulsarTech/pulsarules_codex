package rustfacts

import ts "github.com/odvcencio/gotreesitter"

func (run *collector) params(list *ts.Node) int {
	if list == nil {
		return 0
	}
	count := 0
	for idx := range list.ChildCount() {
		child := list.Child(idx)
		switch run.kindOf(child) {
		case "self_parameter", kindAttribute, kindLineComment, kindBlockComment:
		case kindWildcard:
			count++
		default:
			// A closure takes a bare pattern where a function takes a parameter node.
			if child.IsNamed() && !run.isReceiver(child) {
				count++
			}
		}
	}
	return count
}

func (run *collector) isReceiver(param *ts.Node) bool {
	pattern := param.ChildByFieldName("pattern", run.lang)
	return pattern != nil && run.kindOf(pattern) == "self"
}
