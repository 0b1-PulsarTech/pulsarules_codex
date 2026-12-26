package errortexts

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

type matchSite struct {
	node    *ts.Node
	stack   textalias.Stack[*ts.Node]
	catches []catchBinding
}

func (run *scan) check(
	node *ts.Node, stack textalias.Stack[*ts.Node], catches []catchBinding,
) {
	switch node.Type(run.lang) {
	case "comparison_operator":
		run.checkComparison(node, matchSite{node: node, stack: stack, catches: catches})
	case "call":
		run.checkCall(node, matchSite{node: node, stack: stack, catches: catches})
	case "match_statement":
		run.checkMatch(node, matchSite{node: node, stack: stack, catches: catches})
	}
}

func (run *scan) checkComparison(node *ts.Node, site matchSite) {
	opNode := node.ChildByFieldName("operators", run.lang)
	op := strings.TrimSpace(run.text(opNode))
	if op != "==" && op != "!=" && op != "in" && op != "not in" {
		return
	}
	left, right := comparisonOperands(node, opNode)
	if left == nil || right == nil {
		return
	}
	run.checkPair(left, right, site)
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

func (run *scan) checkPair(left, right *ts.Node, site matchSite) {
	at := int(site.node.StartByte())
	if match, ok := run.sourceOf(left, site.stack, at); ok {
		if text, known := run.knownText(right); known {
			run.add(site, match, text)
			return
		}
	}
	if match, ok := run.sourceOf(right, site.stack, at); ok {
		if text, known := run.knownText(left); known {
			run.add(site, match, text)
		}
	}
}

func (run *scan) checkCall(node *ts.Node, site matchSite) {
	fun := node.ChildByFieldName("function", run.lang)
	args := node.ChildByFieldName("arguments", run.lang)
	if fun == nil || args == nil || fun.Type(run.lang) != "attribute" ||
		args.NamedChildCount() == 0 {
		return
	}
	method := run.attributeName(fun)
	if method != "startswith" && method != "endswith" {
		return
	}
	object := fun.ChildByFieldName("object", run.lang)
	match, ok := run.sourceOf(object, site.stack, int(site.node.StartByte()))
	if !ok {
		return
	}
	if text, known := run.argumentText(args.NamedChild(0)); known {
		run.add(site, match, text)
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

func (run *scan) checkMatch(node *ts.Node, site matchSite) {
	subject := node.ChildByFieldName("subject", run.lang)
	if subject == nil {
		return
	}
	match, ok := run.sourceOf(subject, site.stack, int(site.node.StartByte()))
	if !ok {
		return
	}
	for _, item := range caseClauses(node, run.lang) {
		if text, known := firstPatternText(item, run); known {
			run.add(site, match, text)
			return
		}
	}
}

func caseClauses(node *ts.Node, lang *ts.Language) []*ts.Node {
	var found []*ts.Node
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(lang) != "block" {
			continue
		}
		for caseIdx := range child.NamedChildCount() {
			if clause := child.NamedChild(caseIdx); clause.Type(lang) == "case_clause" {
				found = append(found, clause)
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

func (run *scan) add(site matchSite, match textMatch, text string) {
	run.facts = append(run.facts, syntax.ErrorText{
		Line:   run.line(site.node),
		Source: match.source,
		Caught: run.isCaught(site, match),
		Text:   text,
	})
}
