package tssyntax

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/numbers"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/cssdecl"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

func summarizeMarkup(summary *syntax.File, text string) {
	lines := tsparse.NewLines(text)
	summary.Markup = markupNodes(text, lines)
	for _, fragment := range sfc.Fragments(text) {
		body := text[fragment.Start:fragment.End]
		line := lines.Of(fragment.Start)
		found := numbers.InAttribute(body, line)
		if fragment.Kind == sfc.Expression {
			found = numbers.InExpression(body, line)
		}
		for _, number := range found {
			number.Attr = fragment.Attr
			summary.Numbers = append(summary.Numbers, number)
		}
	}
}

func markupNodes(text string, lines tsparse.Lines) []syntax.MarkupNode {
	var nodes []syntax.MarkupNode
	for _, element := range sfc.Elements(text) {
		if element.Name == "script" || element.Name == "style" {
			continue
		}
		node := syntax.MarkupNode{
			Kind: syntax.MarkupElement, Name: element.Name, Line: lines.Of(element.Start),
		}
		line := lines.Of(element.Start)
		var styles []syntax.MarkupNode
		for _, attr := range sfc.Attributes(text, element) {
			node.Attrs = append(node.Attrs, attr)
			if attr.Name == "style" && !attr.Dynamic {
				styles = append(styles, styleNodes(attr.Value, line)...)
			}
		}
		nodes = append(nodes, node)
		nodes = append(nodes, styles...)
	}
	for _, region := range sfc.Regions(text) {
		if region.Tag != "style" {
			continue
		}
		regionNodes := regionStyleNodes(text[region.Start:region.End], region.Start, lines)
		nodes = append(nodes, regionNodes...)
	}
	return nodes
}

func styleNodes(value string, line int) []syntax.MarkupNode {
	decls := cssdecl.Declarations(value)
	nodes := make([]syntax.MarkupNode, 0, len(decls))
	for _, decl := range decls {
		nodes = append(nodes, syntax.MarkupNode{
			Kind: syntax.MarkupStyle, Name: decl.Property, Value: decl.Value, Line: line,
		})
	}
	return nodes
}

func regionStyleNodes(value string, offset int, lines tsparse.Lines) []syntax.MarkupNode {
	decls := cssdecl.Declarations(value)
	nodes := make([]syntax.MarkupNode, 0, len(decls))
	for _, decl := range decls {
		nodes = append(nodes, syntax.MarkupNode{
			Kind: syntax.MarkupStyle, Name: decl.Property, Value: decl.Value,
			Line: lines.Of(offset + decl.Start),
		})
	}
	return nodes
}
