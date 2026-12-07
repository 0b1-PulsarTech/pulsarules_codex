package shapes

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (qual *Qualifier) bind(node *ts.Node) {
	switch node.Type(qual.lang) {
	case "import_statement":
		qual.bindPlain(node)
	case "import_from_statement":
		qual.bindFrom(node)
	case "if_statement", "try_statement", "block", "except_clause", "else_clause":
		for idx := range node.NamedChildCount() {
			qual.bind(node.NamedChild(idx))
		}
	}
}

func (qual *Qualifier) bindPlain(node *ts.Node) {
	for idx := range node.NamedChildCount() {
		item := node.NamedChild(idx)
		module, alias := qual.text(item), ""
		if item.Type(qual.lang) == "aliased_import" {
			module = qual.text(item.ChildByFieldName("name", qual.lang))
			alias = qual.text(item.ChildByFieldName("alias", qual.lang))
		}
		if alias == "" {
			root, _, _ := strings.Cut(module, ".")
			qual.modules[root] = root
			continue
		}
		qual.modules[alias] = module
	}
}

func (qual *Qualifier) bindFrom(node *ts.Node) {
	source := node.ChildByFieldName("module_name", qual.lang)
	if source == nil {
		return
	}
	module := qual.absolute(qual.text(source))
	for idx := range node.NamedChildCount() {
		item := node.NamedChild(idx)
		if item.StartByte() == source.StartByte() {
			continue
		}
		name, alias := qual.text(item), ""
		if item.Type(qual.lang) == "aliased_import" {
			name = qual.text(item.ChildByFieldName("name", qual.lang))
			alias = qual.text(item.ChildByFieldName("alias", qual.lang))
		}
		if item.Type(qual.lang) == "wildcard_import" {
			continue
		}
		if alias == "" {
			alias = name
		}
		qual.names[alias] = syntax.TypeRef{Package: module, Name: name}
	}
}

func (qual *Qualifier) absolute(module string) string {
	trimmed := strings.TrimLeft(module, ".")
	dots := len(module) - len(trimmed)
	if dots == 0 {
		return module
	}
	base := relativeBase(qual.dir, dots)
	if base == "" || trimmed == "" {
		return base + trimmed
	}
	return base + "." + trimmed
}

func (qual *Qualifier) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(qual.source)
}
