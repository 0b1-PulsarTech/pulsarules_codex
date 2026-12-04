package pyfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const Caps = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags

type collector struct {
	lang   *ts.Language
	source []byte
	out    syntax.File
	frames []int
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) syntax.File {
	run := &collector{lang: lang, source: source}
	run.out.Language = language.Python
	run.visit(root)
	return run.out
}

func (run *collector) visit(node *ts.Node) {
	kind := node.Type(run.lang)
	pushed := run.enter(kind, node)
	run.count(kind, node)
	for idx := range node.ChildCount() {
		if child := node.Child(idx); child.IsNamed() || child.IsMissing() {
			run.visit(child)
		}
	}
	if pushed {
		run.frames = run.frames[:len(run.frames)-1]
	}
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

func (run *collector) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}

func (run *collector) field(node *ts.Node, name string) *ts.Node {
	return node.ChildByFieldName(name, run.lang)
}
