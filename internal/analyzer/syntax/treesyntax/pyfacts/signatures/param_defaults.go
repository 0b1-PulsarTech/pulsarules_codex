package signatures

import ts "github.com/odvcencio/gotreesitter"

func (run *scan) paramDefaults(fn *ts.Node) []string {
	params := fn.ChildByFieldName("parameters", run.lang)
	if params == nil {
		return nil
	}
	var found []string
	for idx := range params.NamedChildCount() {
		value := params.NamedChild(idx).ChildByFieldName("value", run.lang)
		if value != nil {
			found = run.identifiers(value, found)
		}
	}
	return found
}

func (run *scan) identifiers(node *ts.Node, found []string) []string {
	if node.Type(run.lang) == "identifier" {
		found = append(found, node.Text(run.source))
	}
	for idx := range node.NamedChildCount() {
		found = run.identifiers(node.NamedChild(idx), found)
	}
	return found
}
