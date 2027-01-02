package rustfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const Caps = syntax.CapFunctions | syntax.CapParams

type collector struct {
	lang   *ts.Language
	source []byte
	out    syntax.File
	frames []int
}

type scope struct {
	class  string
	isTest bool
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) syntax.File {
	run := &collector{lang: lang, source: source}
	run.out.Language = language.Rust
	run.visit(root, scope{})
	return run.out
}

func (run *collector) visit(node *ts.Node, at scope) {
	if node.IsError() || node.IsMissing() {
		run.out.Partial = append(run.out.Partial, run.span(node))
		if !at.isTest {
			run.recordSwallowed(node)
		}
		return
	}
	kind := run.kindOf(node)
	isFunction := !at.isTest && (kind == kindFunction || kind == kindClosure)
	switch {
	case isFunction:
		run.record(kind, node, at)
		run.frames = append(run.frames, len(run.out.Functions)-1)
		at.class = ""
	case kind == "impl_item":
		at.class = run.typeName(node.ChildByFieldName(fieldType, run.lang))
	case kind == "trait_item":
		at.class = run.typeName(node.ChildByFieldName(fieldName, run.lang))
	}
	if !at.isTest {
		run.count(kind, node)
	}
	run.visitChildren(node, at)
	if isFunction {
		run.frames = run.frames[:len(run.frames)-1]
	}
}

func (run *collector) visitChildren(node *ts.Node, at scope) {
	// Test code is still walked, so what the parser could not read inside it is reported.
	isMarked := false
	for idx := range node.ChildCount() {
		child := node.Child(idx)
		if !child.IsNamed() && !child.IsMissing() {
			continue
		}
		below := at
		switch run.kindOf(child) {
		case kindAttribute:
			isMarked = isMarked || run.isTestAttribute(child)
		case "inner_attribute_item":
			at.isTest = at.isTest || run.isTestAttribute(child)
		case kindLineComment, kindBlockComment:
		default:
			below.isTest = below.isTest || isMarked
			isMarked = false
		}
		run.visit(child, below)
	}
}

func (run *collector) span(node *ts.Node) syntax.Span {
	return syntax.Span{Line: run.line(node), EndLine: run.endLine(node)}
}

func (run *collector) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *collector) endLine(node *ts.Node) int {
	end := node.EndPoint()
	row := int(end.Row) + 1
	if end.Column == 0 && row > run.line(node) {
		row--
	}
	return row
}

func (run *collector) kindOf(node *ts.Node) string { return node.Type(run.lang) }

func (run *collector) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}
