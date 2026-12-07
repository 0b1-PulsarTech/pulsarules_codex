package typeflows

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/shapes"
)

type decorated struct {
	static   bool
	class    bool
	abstract bool
}

func (found *collector) decorationsOf(def *ts.Node) decorated {
	var marks decorated
	for _, text := range found.qual.Decorators(def) {
		switch shapes.LastSegment(text) {
		case "staticmethod":
			marks.static = true
		case "classmethod":
			marks.class = true
		case "abstractmethod":
			marks.abstract = true
		}
	}
	return marks
}

func (found *collector) inputs(qual *shapes.Qualifier, def *ts.Node, skip int) []syntax.TypeRef {
	params := def.ChildByFieldName("parameters", found.qual.Lang())
	if params == nil {
		return nil
	}
	var annotations []*ts.Node
	for idx := range params.NamedChildCount() {
		if idx < skip {
			continue
		}
		annotation := params.NamedChild(idx).ChildByFieldName("type", found.qual.Lang())
		if annotation != nil {
			annotations = append(annotations, annotation)
		}
	}
	return qual.Refs(annotations...)
}

func (found *collector) builds(
	qual *shapes.Qualifier,
	body *ts.Node,
	self string,
) []syntax.TypeRef {
	var built []syntax.TypeRef
	var visit func(*ts.Node)
	lang := found.qual.Lang()
	visit = func(node *ts.Node) {
		if node.Type(lang) == "call" {
			if ref, ok := found.target(qual, node, self); ok && !slices.Contains(built, ref) {
				built = append(built, ref)
			}
		}
		for idx := range node.NamedChildCount() {
			visit(node.NamedChild(idx))
		}
	}
	if body != nil {
		visit(body)
	}
	return built
}

func (found *collector) target(
	qual *shapes.Qualifier, call *ts.Node, self string,
) (syntax.TypeRef, bool) {
	callee := call.ChildByFieldName("function", found.qual.Lang())
	if callee == nil {
		return syntax.TypeRef{}, false
	}
	switch callee.Type(found.qual.Lang()) {
	case "identifier", "attribute":
	default:
		return syntax.TypeRef{}, false
	}
	text := found.qual.Text(callee)
	if text == "cls" && self != "" {
		return qual.Self(self), true
	}
	return qual.Constructed(text)
}
