package nilguards

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapNilGuards

const (
	kindAttribute  = "attribute"
	kindBoolean    = "boolean_operator"
	fieldCondition = "condition"
	fieldBody      = "consequence"
	fieldElse      = "alternative"
)

type scan struct {
	lang   *ts.Language
	source []byte
	found  []syntax.NilGuard
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.NilGuard {
	run := &scan{lang: lang, source: source}
	run.walk(root)
	return run.found
}

func (run *scan) walk(node *ts.Node) {
	const kindIf = "if_statement"
	switch node.Type(run.lang) {
	case kindIf:
		run.branch(node)
	case kindBoolean:
		if run.operator(node) == "and" {
			run.guard(node, run.compared(node.NamedChild(0), present), node.NamedChild(1))
		}
	case "conditional_expression":
		run.ternary(node)
	}
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(run.lang) == kindIf && run.leavesBare(child) {
			cond := child.ChildByFieldName(fieldCondition, run.lang)
			for next := idx + 1; next < node.NamedChildCount(); next++ {
				if run.guard(child, run.compared(cond, absent), node.NamedChild(next)) {
					break
				}
			}
		}
		run.walk(child)
	}
}

func (run *scan) branch(node *ts.Node) {
	cond := node.ChildByFieldName(fieldCondition, run.lang)
	run.guard(node, run.compared(cond, present), node.ChildByFieldName(fieldBody, run.lang))
	run.guard(node, run.compared(cond, absent), node.ChildByFieldName(fieldElse, run.lang))
}

func (run *scan) ternary(node *ts.Node) {
	const parts = 3
	if node.NamedChildCount() != parts {
		return
	}
	cond := node.NamedChild(1)
	run.guard(node, run.compared(cond, present), node.NamedChild(0))
	run.guard(node, run.compared(cond, absent), node.NamedChild(parts-1))
}

func (run *scan) leavesBare(node *ts.Node) bool {
	body := node.ChildByFieldName(fieldBody, run.lang)
	if body == nil || node.ChildByFieldName(fieldElse, run.lang) != nil {
		return false
	}
	switch strings.TrimSpace(body.Text(run.source)) {
	case "return", "return None", "continue", "break":
		return true
	}
	return false
}

func (run *scan) guard(node *ts.Node, operands []string, body *ts.Node) bool {
	isFound := false
	for _, operand := range operands {
		if method := run.calledOn(body, operand); method != "" {
			isFound = true
			run.found = append(run.found, syntax.NilGuard{
				Line: int(node.StartPoint().Row) + 1, Operand: operand, Method: method,
			})
		}
	}
	return isFound
}

func (run *scan) operator(node *ts.Node) string {
	between := run.source[node.NamedChild(0).EndByte():node.NamedChild(1).StartByte()]
	return strings.Join(strings.Fields(string(between)), " ")
}

func (run *scan) calledOn(node *ts.Node, operand string) string {
	if node == nil {
		return ""
	}
	if node.Type(run.lang) == "call" {
		callee := node.ChildByFieldName("function", run.lang)
		if callee != nil && callee.Type(run.lang) == kindAttribute &&
			callee.ChildByFieldName("object", run.lang).Text(run.source) == operand {
			return callee.ChildByFieldName(kindAttribute, run.lang).Text(run.source)
		}
	}
	for idx := range node.NamedChildCount() {
		if method := run.calledOn(node.NamedChild(idx), operand); method != "" {
			return method
		}
	}
	return ""
}
