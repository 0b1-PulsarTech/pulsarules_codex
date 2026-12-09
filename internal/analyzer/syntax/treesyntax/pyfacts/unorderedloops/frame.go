package unorderedloops

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type frame struct {
	*scan
	name string
	body *ts.Node
	sets map[string]bool
}

func (scope *frame) bindParams(params *ts.Node) {
	if params == nil {
		return
	}
	for idx := range params.NamedChildCount() {
		param := params.NamedChild(idx)
		var name *ts.Node
		switch scope.kind(param) {
		case "typed_parameter":
			name = param.NamedChild(0)
		case "typed_default_parameter", "default_parameter":
			name = scope.field(param, "name")
		}
		if name != nil && scope.kind(name) == "identifier" {
			scope.bind(name, scope.field(param, "type"), scope.field(param, "value"))
		}
	}
}

func (scope *frame) bind(target, annotation, value *ts.Node) {
	key := scope.keyOf(target)
	if key == "" {
		return
	}
	scope.sets[key] = (annotation != nil && isSetType(scope.text(annotation))) ||
		(value != nil && scope.isSet(value))
}

func (scope *frame) keyOf(node *ts.Node) string {
	if node == nil {
		return ""
	}
	if kind := scope.kind(node); kind == "identifier" || kind == "attribute" {
		return scope.text(node)
	}
	return ""
}

func (scope *frame) visit(node *ts.Node) {
	if scope.isNested(node) {
		return
	}
	switch scope.kind(node) {
	case "assignment":
		scope.visitAll(node)
		scope.bind(
			scope.field(node, "left"), scope.field(node, "type"), scope.field(node, "right"),
		)
		return
	case "for_statement":
		scope.loop(node)
		return
	}
	scope.visitAll(node)
}

func (scope *frame) visitAll(node *ts.Node) {
	for idx := range node.NamedChildCount() {
		scope.visit(node.NamedChild(idx))
	}
}

func (scope *frame) loop(node *ts.Node) {
	ranged := scope.field(node, "right")
	if ranged != nil && scope.isSet(ranged) {
		scope.emit(node, ranged)
	}
	scope.forget(scope.field(node, "left"))
	scope.visitAll(node)
}

func (scope *frame) forget(target *ts.Node) {
	if target == nil {
		return
	}
	if key := scope.keyOf(target); key != "" {
		delete(scope.sets, key)
		return
	}
	for idx := range target.NamedChildCount() {
		scope.forget(target.NamedChild(idx))
	}
}

func (scope *frame) emit(loop, ranged *ts.Node) {
	targets := scope.appendTargets(loop)
	if len(targets) == 0 {
		return
	}
	built := syntax.UnorderedLoop{
		Line:      scope.line(loop),
		EndLine:   scope.endLine(loop),
		Func:      scope.name,
		Ranged:    scope.text(ranged),
		Container: syntax.ContainerSet,
	}
	for _, target := range targets {
		built.Appends = append(built.Appends, scope.flow(loop, target))
	}
	scope.found = append(scope.found, built)
}

func (scope *frame) isSet(node *ts.Node) bool {
	switch scope.kind(node) {
	case "set", "set_comprehension":
		return true
	case "parenthesized_expression":
		return node.NamedChildCount() == 1 && scope.isSet(node.NamedChild(0))
	case "identifier", "attribute":
		return scope.sets[scope.text(node)]
	case "call":
		return scope.isSetCall(node)
	case "binary_operator":
		switch scope.text(scope.field(node, "operator")) {
		case "|", "&", "-", "^":
			return scope.isSet(scope.field(node, "left"))
		}
	}
	return false
}

func (scope *frame) isSetCall(call *ts.Node) bool {
	callee := scope.field(call, "function")
	if callee == nil {
		return false
	}
	switch scope.text(callee) {
	case "set", "frozenset":
		return true
	}
	if scope.kind(callee) != "attribute" {
		return false
	}
	switch scope.text(scope.field(callee, "attribute")) {
	case "union", "intersection", "difference", "symmetric_difference", "copy":
		return scope.isSet(scope.field(callee, "object"))
	}
	return false
}

func isSetType(annotation string) bool {
	base, _, _ := strings.Cut(strings.TrimSpace(annotation), "[")
	if cut := strings.LastIndex(base, "."); cut >= 0 {
		base = base[cut+1:]
	}
	switch base {
	case "set", "frozenset", "Set", "FrozenSet", "AbstractSet", "MutableSet":
		return true
	}
	return false
}
