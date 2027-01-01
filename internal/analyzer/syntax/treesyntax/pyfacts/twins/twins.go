package twins

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
)

const Caps = syntax.CapTwins

type scan struct {
	lang   *ts.Language
	source []byte
	found  []syntax.Twin
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Twin {
	run := &scan{lang: lang, source: source}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	if node == nil {
		return
	}
	if node.Type(run.lang) == "if_statement" {
		if twin, ok := run.twin(node); ok {
			run.found = append(run.found, twin)
		}
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) twin(node *ts.Node) (syntax.Twin, bool) {
	var clause *ts.Node
	for _, child := range nodes.Named(node) {
		switch child.Type(run.lang) {
		case "elif_clause":
			return syntax.Twin{}, false
		case "else_clause":
			clause = child
		}
	}
	if clause == nil {
		return syntax.Twin{}, false
	}
	const maxStatements = 3
	then := run.body(node.ChildByFieldName("consequence", run.lang))
	other := run.body(clause.ChildByFieldName("body", run.lang))
	if len(then) != len(other) || len(then) == 0 || len(then) > maxStatements {
		return syntax.Twin{}, false
	}
	thenParts, ok := run.statements(then)
	if !ok {
		return syntax.Twin{}, false
	}
	elseParts, ok := run.statements(other)
	if !ok {
		return syntax.Twin{}, false
	}
	return syntax.Twin{
		Line:      run.line(node),
		ElseLine:  run.line(clause),
		Condition: run.expr(node.ChildByFieldName("condition", run.lang)),
		Then:      thenParts,
		Else:      elseParts,
	}, true
}

func (run *scan) body(block *ts.Node) []*ts.Node {
	if block == nil {
		return nil
	}
	var list []*ts.Node
	for _, child := range nodes.Named(block) {
		if child.Type(run.lang) != "comment" {
			list = append(list, child)
		}
	}
	return list
}

func (run *scan) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *scan) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return syntax.OneLine(node.Text(run.source))
}
