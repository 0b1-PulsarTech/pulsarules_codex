package jsxmarkup

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapMarkup

func Collect(root *ast.Node, lineOf func(pos int) int) []syntax.MarkupNode {
	var nodes []syntax.MarkupNode
	walk(root, lineOf, &nodes)
	return nodes
}

func walk(node *ast.Node, lineOf func(pos int) int, out *[]syntax.MarkupNode) {
	if node == nil || node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	switch node.Kind {
	case ast.KindJsxElement:
		opening := node.AsJsxElement().OpeningElement
		if opening != nil {
			*out = append(*out, nodeOf(
				tagName(opening.AsJsxOpeningElement().TagName),
				opening.AsJsxOpeningElement().Attributes,
				lineOf(node.Pos()),
			))
		}
	case ast.KindJsxSelfClosingElement:
		self := node.AsJsxSelfClosingElement()
		*out = append(*out, nodeOf(
			tagName(self.TagName), self.Attributes, lineOf(node.Pos()),
		))
	}
	node.ForEachChild(func(child *ast.Node) bool {
		walk(child, lineOf, out)
		return false
	})
}

func nodeOf(name string, attributes *ast.Node, line int) syntax.MarkupNode {
	return syntax.MarkupNode{
		Kind: syntax.MarkupElement, Name: name, Line: line, Attrs: attrsOf(attributes),
	}
}

func attrsOf(attributes *ast.Node) []syntax.MarkupAttr {
	if attributes == nil {
		return nil
	}
	list := attributes.AsJsxAttributes().Properties
	if list == nil {
		return nil
	}
	var attrs []syntax.MarkupAttr
	for _, prop := range list.Nodes {
		if prop.Kind != ast.KindJsxAttribute {
			continue
		}
		attr := prop.AsJsxAttribute()
		name := tagName(attr.Name())
		if name == "" {
			continue
		}
		if name == "className" {
			name = "class"
		}
		attrs = append(attrs, attrOf(name, attr.Initializer))
	}
	return attrs
}

func attrOf(name string, initializer *ast.Node) syntax.MarkupAttr {
	attr := syntax.MarkupAttr{Name: name}
	if initializer == nil {
		return attr
	}
	if initializer.Kind == ast.KindStringLiteral {
		attr.Value = initializer.Text()
		return attr
	}
	attr.Dynamic = true
	return attr
}

func tagName(node *ast.Node) string {
	if node == nil {
		return ""
	}
	switch node.Kind {
	case ast.KindIdentifier, ast.KindJsxNamespacedName:
		return node.Text()
	case ast.KindThisKeyword:
		return "this"
	case ast.KindPropertyAccessExpression:
		access := node.AsPropertyAccessExpression()
		base := tagName(access.Expression)
		name := access.Name().Text()
		if base == "" {
			return name
		}
		return base + "." + name
	}
	return ""
}
