package errortexts

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

type textMatch struct {
	source     string
	conversion bool
}

func (run *scan) sourceOf(
	node *ts.Node, stack textalias.Stack[*ts.Node], at int,
) (textMatch, bool) {
	node = run.unparen(node)
	if node == nil {
		return textMatch{}, false
	}
	const kindTernary = "conditional_expression"
	switch node.Type(run.lang) {
	case kindIdentifier:
		var conversion bool
		source, ok := stack.Source(run.text(node), at, func(
			value *ts.Node, outer textalias.Stack[*ts.Node],
		) (string, bool) {
			match, ok := run.sourceOf(value, outer, int(value.StartByte()))
			if ok {
				conversion = match.conversion
			}
			return match.source, ok
		})
		if !ok {
			return textMatch{}, false
		}
		return textMatch{source: source, conversion: conversion}, true
	case "attribute":
		if run.attributeName(node) == "message" {
			return run.objectMatch(node)
		}
		return textMatch{}, false
	case "subscript":
		return run.argsMatch(node)
	case "call":
		return run.callSource(node, stack)
	case kindTernary:
		return run.ternaryMatch(node, stack)
	}
	return textMatch{}, false
}

func (run *scan) callSource(
	node *ts.Node, stack textalias.Stack[*ts.Node],
) (textMatch, bool) {
	fun := node.ChildByFieldName("function", run.lang)
	args := node.ChildByFieldName("arguments", run.lang)
	if fun == nil || args == nil {
		return textMatch{}, false
	}
	switch fun.Type(run.lang) {
	case kindIdentifier:
		if run.text(fun) != "str" || args.NamedChildCount() != 1 {
			return textMatch{}, false
		}
		parts, ok := run.chainParts(args.NamedChild(0))
		if !ok {
			return textMatch{}, false
		}
		return textMatch{source: strings.Join(parts, "."), conversion: true}, true
	case "attribute":
		method := run.attributeName(fun)
		if args.NamedChildCount() != 0 || !isCaseTrim(method) {
			return textMatch{}, false
		}
		object := fun.ChildByFieldName("object", run.lang)
		return run.sourceOf(object, stack, int(object.StartByte()))
	}
	return textMatch{}, false
}

func (run *scan) ternaryMatch(
	node *ts.Node, stack textalias.Stack[*ts.Node],
) (textMatch, bool) {
	if node.NamedChildCount() <= 2 {
		return textMatch{}, false
	}
	thenNode, elseNode := node.NamedChild(0), node.NamedChild(2)
	thenMatch, ok := run.sourceOf(thenNode, stack, int(thenNode.StartByte()))
	if !ok {
		return textMatch{}, false
	}
	elseMatch, ok := run.sourceOf(elseNode, stack, int(elseNode.StartByte()))
	if !ok || thenMatch.source != elseMatch.source {
		return textMatch{}, false
	}
	return textMatch{
		source:     thenMatch.source,
		conversion: thenMatch.conversion || elseMatch.conversion,
	}, true
}

func isCaseTrim(method string) bool {
	switch method {
	case "lower", "upper", "strip", "casefold":
		return true
	}
	return false
}

func (run *scan) attributeName(node *ts.Node) string {
	return run.text(node.ChildByFieldName("attribute", run.lang))
}

func (run *scan) objectMatch(node *ts.Node) (textMatch, bool) {
	parts, ok := run.chainParts(node.ChildByFieldName("object", run.lang))
	if !ok {
		return textMatch{}, false
	}
	return textMatch{source: strings.Join(parts, ".")}, true
}

func (run *scan) argsMatch(subscript *ts.Node) (textMatch, bool) {
	value := subscript.ChildByFieldName("value", run.lang)
	if value == nil || value.Type(run.lang) != "attribute" ||
		run.attributeName(value) != "args" {
		return textMatch{}, false
	}
	if index := subscriptIndex(subscript, run.lang); index == nil || run.text(index) != "0" {
		return textMatch{}, false
	}
	return run.objectMatch(value)
}

func subscriptIndex(node *ts.Node, lang *ts.Language) *ts.Node {
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		if child.Type(lang) == "integer" {
			return child
		}
	}
	return nil
}

func (run *scan) chainParts(node *ts.Node) ([]string, bool) {
	node = run.unparen(node)
	if node == nil {
		return nil, false
	}
	switch node.Type(run.lang) {
	case kindIdentifier:
		return []string{run.text(node)}, true
	case "attribute":
		base, ok := run.chainParts(node.ChildByFieldName("object", run.lang))
		if !ok {
			return nil, false
		}
		return append(base, run.attributeName(node)), true
	}
	return nil, false
}

func (run *scan) unparen(node *ts.Node) *ts.Node {
	for node != nil && node.Type(run.lang) == "parenthesized_expression" &&
		node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	return node
}
