package calls

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

type binding struct{ module, member string }

func (run *scan) bind(node *ts.Node) {
	const (
		kindImport = "import_statement"
		kindFrom   = "import_from_statement"
	)
	switch node.Type(run.lang) {
	case kindImport:
		run.bindPlain(node)
		return
	case kindFrom:
		run.bindFrom(node)
		return
	}
	for idx := range node.NamedChildCount() {
		run.bind(node.NamedChild(idx))
	}
}

func (run *scan) bindPlain(node *ts.Node) {
	for idx := range node.NamedChildCount() {
		module, alias := run.importName(node.NamedChild(idx))
		if alias != "" {
			run.bound[alias] = binding{module: module}
			continue
		}
		root, _, _ := strings.Cut(module, ".")
		run.bound[root] = binding{module: root}
	}
}

func (run *scan) bindFrom(node *ts.Node) {
	moduleNode := node.ChildByFieldName("module_name", run.lang)
	if moduleNode == nil {
		return
	}
	module := run.text(moduleNode)
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.StartByte() == moduleNode.StartByte() {
			continue
		}
		member, alias := run.importName(child)
		if alias == "" {
			alias = member
		}
		run.bound[alias] = binding{module: module, member: member}
	}
}

func (run *scan) importName(node *ts.Node) (name, alias string) {
	const kindAliased = "aliased_import"
	if node.Type(run.lang) != kindAliased {
		return run.text(node), ""
	}
	return run.text(node.ChildByFieldName("name", run.lang)),
		run.text(node.ChildByFieldName("alias", run.lang))
}
