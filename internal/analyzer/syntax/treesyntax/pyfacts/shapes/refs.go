package shapes

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/signatures"
)

func (qual *Qualifier) Refs(nodes ...*ts.Node) []syntax.TypeRef {
	var found []syntax.TypeRef
	for _, node := range nodes {
		found = qual.collectRefs(found, node)
	}
	return found
}

func (qual *Qualifier) collectRefs(found []syntax.TypeRef, node *ts.Node) []syntax.TypeRef {
	node = qual.unwrap(node)
	if node == nil {
		return found
	}
	switch node.Type(qual.lang) {
	case "identifier", "attribute":
		return qual.addRef(found, parts(qual.text(node)))
	case "generic_type", "subscript":
		return qual.subscriptRefs(found, node)
	case "union_type", "binary_operator", "list", "tuple":
		return qual.eachRefs(found, nodes.Named(node))
	case "string":
		if inner, expr, ok := signatures.Quoted(qual.lang, qual.source, node); ok {
			return qual.withSource(inner).collectRefs(found, expr)
		}
	}
	return found
}

func (qual *Qualifier) eachRefs(found []syntax.TypeRef, nodes []*ts.Node) []syntax.TypeRef {
	for _, node := range nodes {
		found = qual.collectRefs(found, node)
	}
	return found
}

func (qual *Qualifier) subscriptRefs(found []syntax.TypeRef, node *ts.Node) []syntax.TypeRef {
	head, elements, ok := signatures.Subscript(qual.lang, qual.source, node)
	if !ok {
		return qual.eachRefs(found, nodes.Named(node))
	}
	switch lastSegment(head) {
	case "Literal":
		return found
	case "Annotated":
		elements = elements[:1]
	}
	return qual.eachRefs(qual.addRef(found, parts(head)), elements)
}

func (qual *Qualifier) addRef(found []syntax.TypeRef, path []string) []syntax.TypeRef {
	if len(path) == 1 && qual.skip[path[0]] {
		return found
	}
	target := qual.resolve(path)
	if target.std || slices.Contains(found, target.ref) {
		return found
	}
	return append(found, target.ref)
}
