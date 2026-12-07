package shapes

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/signatures"
)

func (qual *Qualifier) unwrap(node *ts.Node) *ts.Node {
	for node != nil && node.NamedChildCount() == 1 {
		switch node.Type(qual.lang) {
		case "type", "parenthesized_expression":
			node = node.NamedChild(0)
		default:
			return node
		}
	}
	return node
}

func (qual *Qualifier) Kind(node *ts.Node) syntax.TypeKind {
	node = qual.unwrap(node)
	if node == nil {
		return syntax.KindOther
	}
	switch node.Type(qual.lang) {
	case "identifier", "attribute":
		return qual.nameKindOf(parts(qual.text(node)))
	case "generic_type", "subscript":
		return qual.subscriptKind(node)
	case "union_type", "binary_operator":
		return qual.unionKind([]*ts.Node{node})
	case "string":
		if inner, expr, ok := signatures.Quoted(qual.lang, qual.source, node); ok {
			return qual.withSource(inner).Kind(expr)
		}
	}
	return syntax.KindOther
}

func (qual *Qualifier) nameKindOf(path []string) syntax.TypeKind {
	if len(path) == 1 && qual.skip[path[0]] {
		return syntax.KindOther
	}
	found := qual.resolve(path)
	if found.std {
		return nameKind(found.ref.Name)
	}
	if found.ref.Package == qual.pkgPath && qual.interfaces[found.ref.Name] {
		return syntax.KindInterface
	}
	return syntax.KindNamed
}

func (qual *Qualifier) subscriptKind(node *ts.Node) syntax.TypeKind {
	head, elements, ok := signatures.Subscript(qual.lang, qual.source, node)
	if !ok {
		return syntax.KindOther
	}
	switch lastSegment(head) {
	case "Optional", "Annotated", "ClassVar", "Final", "Required", "NotRequired", "ReadOnly":
		return qual.Kind(elements[0])
	case "Union":
		return qual.unionKind(elements)
	case "Literal":
		return syntax.KindOther
	}
	return qual.nameKindOf(parts(head))
}

func (qual *Qualifier) unionKind(nodes []*ts.Node) syntax.TypeKind {
	kept := make([]*ts.Node, 0, len(nodes))
	for _, node := range nodes {
		kept = append(kept, qual.alternatives(node)...)
	}
	if len(kept) != 1 {
		return syntax.KindOther
	}
	return qual.Kind(kept[0])
}

func (qual *Qualifier) alternatives(node *ts.Node) []*ts.Node {
	node = qual.unwrap(node)
	switch node.Type(qual.lang) {
	case "none":
		return nil
	case "union_type":
		var found []*ts.Node
		for idx := range node.NamedChildCount() {
			found = append(found, qual.alternatives(node.NamedChild(idx))...)
		}
		return found
	case "binary_operator":
		if qual.text(node.ChildByFieldName("operator", qual.lang)) == "|" {
			return append(
				qual.alternatives(node.ChildByFieldName("left", qual.lang)),
				qual.alternatives(node.ChildByFieldName("right", qual.lang))...,
			)
		}
	}
	return []*ts.Node{node}
}
