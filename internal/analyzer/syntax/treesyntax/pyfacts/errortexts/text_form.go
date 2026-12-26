package errortexts

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

const (
	kindFunction   = "function_definition"
	kindLambda     = "lambda"
	kindIdentifier = "identifier"
	kindAssignment = "assignment"
)

type visitKey struct {
	scope *scope
	name  string
}

func (run *scan) sourceOf(node *ts.Node, stack []*scope) (string, bool) {
	return run.sourceOfSeen(node, stack, map[visitKey]bool{})
}

func (run *scan) sourceOfSeen(
	node *ts.Node, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	node = run.unparen(node)
	if node == nil {
		return "", false
	}
	switch node.Type(run.lang) {
	case kindIdentifier:
		return run.aliasSource(run.text(node), stack, visiting)
	case "attribute":
		if run.attributeName(node) == "message" {
			return run.objectSource(node)
		}
	case "subscript":
		return run.argsSource(node)
	case "call":
		return run.callSource(node, stack, visiting)
	}
	return "", false
}

func (run *scan) callSource(
	node *ts.Node, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	fun := node.ChildByFieldName("function", run.lang)
	args := node.ChildByFieldName("arguments", run.lang)
	if fun == nil || args == nil {
		return "", false
	}
	switch fun.Type(run.lang) {
	case kindIdentifier:
		if run.text(fun) != "str" || args.NamedChildCount() != 1 {
			return "", false
		}
		parts, ok := run.chainParts(args.NamedChild(0))
		return strings.Join(parts, "."), ok
	case "attribute":
		method := run.attributeName(fun)
		if args.NamedChildCount() != 0 || !isCaseTrim(method) {
			return "", false
		}
		return run.sourceOfSeen(fun.ChildByFieldName("object", run.lang), stack, visiting)
	}
	return "", false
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

func (run *scan) objectSource(attribute *ts.Node) (string, bool) {
	parts, ok := run.chainParts(attribute.ChildByFieldName("object", run.lang))
	return strings.Join(parts, "."), ok
}

func (run *scan) argsSource(subscript *ts.Node) (string, bool) {
	value := subscript.ChildByFieldName("value", run.lang)
	if value == nil || value.Type(run.lang) != "attribute" ||
		run.attributeName(value) != "args" {
		return "", false
	}
	index := subscriptIndex(subscript, run.lang)
	if index == nil || run.text(index) != "0" {
		return "", false
	}
	return run.objectSource(value)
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

func (run *scan) aliasSource(
	name string, stack []*scope, visiting map[visitKey]bool,
) (string, bool) {
	for idx, held := range slices.Backward(stack) {
		item := held.assignments[name]
		if item == nil {
			continue
		}
		if item.count != 1 || item.rhs == nil {
			return "", false
		}
		key := visitKey{scope: held, name: name}
		if visiting[key] {
			return "", false
		}
		visiting[key] = true
		source, ok := run.sourceOfSeen(item.rhs, stack[:idx+1], visiting)
		delete(visiting, key)
		return source, ok
	}
	return "", false
}
