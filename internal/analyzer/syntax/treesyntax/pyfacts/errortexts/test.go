package errortexts

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) check(node *ts.Node, stack []*scope, catches []string) {
	switch node.Type(run.lang) {
	case "comparison_operator":
		run.checkComparison(node, stack, catches)
	case "call":
		run.checkCall(node, stack, catches)
	case "match_statement":
		run.checkMatch(node, stack, catches)
	}
}

type site struct {
	node    *ts.Node
	stack   []*scope
	catches []string
}

func (run *scan) checkComparison(node *ts.Node, stack []*scope, catches []string) {
	opNode := node.ChildByFieldName("operators", run.lang)
	op := strings.TrimSpace(run.text(opNode))
	if op != "==" && op != "!=" && op != "in" && op != "not in" {
		return
	}
	left, right := comparisonOperands(node, opNode)
	if left == nil || right == nil {
		return
	}
	run.checkPair(left, right, site{node: node, stack: stack, catches: catches})
}

func comparisonOperands(node, opNode *ts.Node) (left, right *ts.Node) {
	var operands []*ts.Node
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if opNode != nil && child.StartByte() == opNode.StartByte() &&
			child.EndByte() == opNode.EndByte() {
			continue
		}
		operands = append(operands, child)
	}
	if len(operands) != 2 {
		return nil, nil
	}
	return operands[0], operands[1]
}

func (run *scan) checkPair(left, right *ts.Node, at site) {
	if source, ok := run.sourceOf(left, at.stack); ok {
		if text, known := run.knownText(right); known {
			run.add(at.node, source, text, at.catches)
			return
		}
	}
	if source, ok := run.sourceOf(right, at.stack); ok {
		if text, known := run.knownText(left); known {
			run.add(at.node, source, text, at.catches)
		}
	}
}

func (run *scan) checkCall(node *ts.Node, stack []*scope, catches []string) {
	fun := node.ChildByFieldName("function", run.lang)
	args := node.ChildByFieldName("arguments", run.lang)
	if fun == nil || args == nil || fun.Type(run.lang) != "attribute" {
		return
	}
	method := run.attributeName(fun)
	if method != "startswith" && method != "endswith" || args.NamedChildCount() == 0 {
		return
	}
	source, ok := run.sourceOfSeen(
		fun.ChildByFieldName("object", run.lang), stack, map[visitKey]bool{},
	)
	if !ok {
		return
	}
	if text, known := run.argumentText(args.NamedChild(0)); known {
		run.add(node, source, text, catches)
	}
}

func (run *scan) argumentText(node *ts.Node) (string, bool) {
	if text, known := run.knownText(node); known {
		return text, true
	}
	if node.Type(run.lang) == "tuple" {
		for idx := range node.NamedChildCount() {
			if text, known := run.knownText(node.NamedChild(idx)); known {
				return text, true
			}
		}
	}
	return "", false
}

func (run *scan) checkMatch(node *ts.Node, stack []*scope, catches []string) {
	subject := node.ChildByFieldName("subject", run.lang)
	if subject == nil {
		return
	}
	source, ok := run.sourceOf(subject, stack)
	if !ok {
		return
	}
	for _, item := range caseClauses(node, run.lang) {
		if text, known := firstPatternText(item, run); known {
			run.add(node, source, text, catches)
			return
		}
	}
}

func caseClauses(node *ts.Node, lang *ts.Language) []*ts.Node {
	var found []*ts.Node
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(lang) == "block" {
			for caseIdx := range child.NamedChildCount() {
				if clause := child.NamedChild(caseIdx); clause.Type(lang) == "case_clause" {
					found = append(found, clause)
				}
			}
		}
	}
	return found
}

func firstPatternText(clause *ts.Node, run *scan) (string, bool) {
	for idx := range clause.NamedChildCount() {
		child := clause.NamedChild(idx)
		if child.Type(run.lang) == "block" {
			return "", false
		}
		if text, ok := patternText(child, run); ok {
			return text, true
		}
	}
	return "", false
}

func patternText(node *ts.Node, run *scan) (string, bool) {
	if node.Type(run.lang) == "string" {
		return run.knownText(node)
	}
	if node.Type(run.lang) == "block" {
		return "", false
	}
	for idx := range node.NamedChildCount() {
		if text, ok := patternText(node.NamedChild(idx), run); ok {
			return text, true
		}
	}
	return "", false
}

func (run *scan) add(node *ts.Node, source, text string, catches []string) {
	first, _, _ := strings.Cut(source, ".")
	caught := slices.Contains(catches, first)
	run.facts = append(run.facts, syntax.ErrorText{
		Line: run.line(node), Source: source, Caught: caught, Text: text,
	})
}
