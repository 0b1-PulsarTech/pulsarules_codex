package scopes

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/scopebuild"
)

const Caps = syntax.CapScopes

const (
	kindAsTarget    = "as_pattern_target"
	fieldName       = "name"
	fieldParameters = "parameters"
	fieldBody       = "body"
	fieldLeft       = "left"
	fieldRight      = "right"
)

type scan struct {
	lang    *ts.Language
	source  []byte
	builder scopebuild.Builder
	outer   map[string]bool

	isLiteralParam bool
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Scope {
	run := &scan{lang: lang, source: source}
	// Module-level names are package state, not a scope a nested name can shadow.
	run.builder.EnterBlind()
	run.walk(root)
	return run.builder.Scopes()
}

func (run *scan) walk(node *ts.Node) {
	if node == nil {
		return
	}
	switch kind := node.Type(run.lang); kind {
	case "function_definition":
		run.function(node)
	case "lambda":
		run.scoped(node, func() {
			run.isLiteralParam = true
			run.bindParams(run.field(node, fieldParameters))
			run.isLiteralParam = false
		})
	case "class_definition":
		run.class(node)
	case "assignment":
		run.assignment(node)
	case "for_statement":
		run.loop(node)
	case "named_expression":
		run.children(node)
		run.bind(run.field(node, fieldName))
	case kindAsTarget:
		run.bind(node)
	case "global_statement", "nonlocal_statement":
		run.markOuter(node)
	case "list_comprehension", "set_comprehension", "dictionary_comprehension",
		"generator_expression":
		run.comprehension(node)
	default:
		run.children(node)
	}
}

func (run *scan) children(node *ts.Node) {
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) scoped(node *ts.Node, declare func()) {
	saved := run.outer
	run.outer = nil
	run.builder.Enter(run.line(node))
	declare()
	run.walk(run.field(node, fieldBody))
	run.builder.Leave()
	run.outer = saved
}

func (run *scan) function(node *ts.Node) {
	run.bind(run.field(node, fieldName))
	run.scoped(node, func() { run.bindParams(run.field(node, fieldParameters)) })
}

func (run *scan) class(node *ts.Node) {
	run.bind(run.field(node, fieldName))
	run.builder.EnterBlind()
	run.walk(run.field(node, fieldBody))
	run.builder.Leave()
}

func (run *scan) comprehension(node *ts.Node) {
	const kindClause = "for_in_clause"

	run.builder.Enter(run.line(node))
	for idx := range node.NamedChildCount() {
		if clause := node.NamedChild(idx); clause.Type(run.lang) == kindClause {
			run.bind(run.field(clause, fieldLeft))
		}
	}
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(run.lang) == kindClause {
			child = run.field(child, fieldRight)
		}
		run.walk(child)
	}
	run.builder.Leave()
}

func (run *scan) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *scan) field(node *ts.Node, name string) *ts.Node {
	return node.ChildByFieldName(name, run.lang)
}
