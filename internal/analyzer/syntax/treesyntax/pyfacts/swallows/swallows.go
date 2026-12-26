package swallows

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapSwallows

type scan struct {
	lang   *ts.Language
	source []byte
	found  []syntax.Swallow
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.Swallow {
	run := &scan{lang: lang, source: source}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	switch node.Type(run.lang) {
	case "except_clause", "except_group_clause":
		run.handler(node)
	case "call":
		run.suppressed(node)
	}
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx))
	}
}

func (run *scan) handler(node *ts.Node) {
	const kindBlock = "block"
	var types []string
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(run.lang) != kindBlock {
			types = append(types, run.types(child)...)
			continue
		}
		if kind, ok := run.swallows(child); ok {
			run.found = append(run.found, syntax.Swallow{
				Line: line(node), EndLine: run.endLine(child), Types: types, Kind: kind,
			})
		}
	}
}

func (run *scan) types(node *ts.Node) []string {
	switch node.Type(run.lang) {
	case "comment":
		return nil
	case "as_pattern":
		return run.types(node.NamedChild(0))
	case "tuple", "parenthesized_expression":
		var types []string
		for idx := range node.NamedChildCount() {
			types = append(types, run.types(node.NamedChild(idx))...)
		}
		return types
	}
	return []string{node.Text(run.source)}
}

func (run *scan) swallows(block *ts.Node) (syntax.SwallowKind, bool) {
	kind := syntax.SwallowEmpty
	for idx := range block.NamedChildCount() {
		statement := block.NamedChild(idx)
		if statement.Type(run.lang) == "expression_statement" {
			statement = statement.NamedChild(0)
		}
		switch statement.Type(run.lang) {
		case "comment", "pass_statement", "ellipsis", "continue_statement":
		case "return_statement":
			if statement.NamedChildCount() > 0 && !run.isDefault(statement.NamedChild(0)) {
				return "", false
			}
			kind = syntax.SwallowDefault
		default:
			return "", false
		}
	}
	return kind, true
}

func (run *scan) isDefault(value *ts.Node) bool {
	switch value.Type(run.lang) {
	case "none", "true", "false", "integer", "float":
		return true
	case "list", "dictionary", "tuple":
		return value.NamedChildCount() == 0
	case "string":
		return len(value.Text(run.source)) == len("''")
	}
	return false
}

func (run *scan) suppressed(node *ts.Node) {
	callee := node.ChildByFieldName("function", run.lang)
	args := node.ChildByFieldName("arguments", run.lang)
	if callee == nil || args == nil {
		return
	}
	if name := callee.Text(run.source); name != "contextlib.suppress" && name != "suppress" {
		return
	}
	var types []string
	for idx := range args.NamedChildCount() {
		types = append(types, run.types(args.NamedChild(idx))...)
	}
	if len(types) > 0 {
		run.found = append(run.found, syntax.Swallow{
			Line: line(node), EndLine: run.endLine(node), Types: types, Kind: syntax.SwallowEmpty,
		})
	}
}

func line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *scan) endLine(node *ts.Node) int {
	end := node.EndPoint()
	row := int(end.Row) + 1
	if end.Column == 0 && row > line(node) {
		row--
	}
	return row
}
