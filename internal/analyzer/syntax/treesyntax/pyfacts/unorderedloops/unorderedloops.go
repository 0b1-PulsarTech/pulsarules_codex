package unorderedloops

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapUnorderedLoops

type scan struct {
	lang   *ts.Language
	source []byte
	found  []syntax.UnorderedLoop
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.UnorderedLoop {
	run := &scan{lang: lang, source: source}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	if node.Type(run.lang) == "function_definition" {
		run.function(node)
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) function(node *ts.Node) {
	body := node.ChildByFieldName("body", run.lang)
	if body == nil {
		return
	}
	scope := &frame{
		scan: run,
		name: run.text(node.ChildByFieldName("name", run.lang)),
		body: body,
		sets: map[string]bool{},
	}
	scope.bindParams(node.ChildByFieldName("parameters", run.lang))
	scope.visit(body)
}

func (run *scan) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}

func (run *scan) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *scan) endLine(node *ts.Node) int { return int(node.EndPoint().Row) + 1 }

func (run *scan) field(node *ts.Node, name string) *ts.Node {
	return node.ChildByFieldName(name, run.lang)
}

func (run *scan) kind(node *ts.Node) string { return node.Type(run.lang) }

func (run *scan) isNested(node *ts.Node) bool {
	switch run.kind(node) {
	case "function_definition", "lambda", "class_definition":
		return true
	}
	return false
}
