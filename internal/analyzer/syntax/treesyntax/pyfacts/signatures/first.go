package signatures

import ts "github.com/odvcencio/gotreesitter"

func (run *scan) firstStatement(fn *ts.Node) int {
	body := fn.ChildByFieldName("body", run.lang)
	if body == nil {
		return 0
	}
	for idx := range body.NamedChildCount() {
		child := body.NamedChild(idx)
		if child.Type(run.lang) != "comment" {
			return int(child.StartPoint().Row) + 1
		}
	}
	return 0
}
