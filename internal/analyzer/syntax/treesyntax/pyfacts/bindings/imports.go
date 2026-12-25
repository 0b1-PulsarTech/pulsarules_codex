package bindings

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *scan) imports(node *ts.Node) {
	module := node.ChildByFieldName("module_name", run.lang)
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if module != nil && child.StartByte() == module.StartByte() {
			continue
		}
		local, origin := run.imported(child)
		if module != nil {
			origin = module.Text(run.source) + " " + origin
		} else if child.Type(run.lang) != "aliased_import" {
			// Every plain dotted import of one package binds that same package.
			origin = local
		}
		run.origin(local, origin)
	}
}

func (run *scan) imported(node *ts.Node) (local, origin string) {
	if node.Type(run.lang) != "aliased_import" {
		origin = node.Text(run.source)
		local, _, _ = strings.Cut(origin, ".")
		return local, origin
	}
	name := node.ChildByFieldName("name", run.lang)
	alias := node.ChildByFieldName("alias", run.lang)
	return alias.Text(run.source), name.Text(run.source)
}
