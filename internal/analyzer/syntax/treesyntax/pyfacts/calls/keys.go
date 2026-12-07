package calls

import (
	ts "github.com/odvcencio/gotreesitter"
)

func (run *scan) keys(list *ts.Node) []string {
	const (
		kindKeyword = "keyword_argument"
		kindSplat   = "dictionary_splat"
		fieldName   = "name"
		splatMark   = "**"
	)
	var found []string
	for idx := range list.NamedChildCount() {
		child := list.NamedChild(idx)
		switch child.Type(run.lang) {
		case kindKeyword:
			found = append(found, run.text(child.ChildByFieldName(fieldName, run.lang)))
		case kindSplat:
			found = append(found, splatMark)
		}
	}
	return found
}
