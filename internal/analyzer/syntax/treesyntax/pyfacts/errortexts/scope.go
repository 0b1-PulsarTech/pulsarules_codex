package errortexts

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

const (
	kindIdentifier = "identifier"
	kindAssignment = "assignment"
)

func pushScope(stack textalias.Stack[*ts.Node]) textalias.Stack[*ts.Node] {
	return append(slices.Clone(stack), &textalias.Scope[*ts.Node]{})
}

func topScope(stack textalias.Stack[*ts.Node]) *textalias.Scope[*ts.Node] {
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

func (run *scan) enterFunction(
	stack textalias.Stack[*ts.Node], node *ts.Node,
) textalias.Stack[*ts.Node] {
	stack = pushScope(stack)
	parameters := node.ChildByFieldName("parameters", run.lang)
	for _, name := range run.paramNames(parameters) {
		topScope(stack).Hide(name, textalias.Span{})
	}
	return stack
}

func (run *scan) paramNames(parameters *ts.Node) []string {
	if parameters == nil {
		return nil
	}
	var names []string
	for idx := range parameters.NamedChildCount() {
		child := parameters.NamedChild(idx)
		switch child.Type(run.lang) {
		case kindIdentifier, "list_splat_pattern", "dictionary_splat_pattern":
			names = append(names, run.firstName(child))
		case "default_parameter", "typed_default_parameter":
			name := child.ChildByFieldName("name", run.lang)
			if name != nil {
				names = append(names, run.firstName(name))
			}
		case "typed_parameter":
			if child.NamedChildCount() > 0 {
				names = append(names, run.firstName(child.NamedChild(0)))
			}
		}
	}
	return names
}

func (run *scan) firstName(node *ts.Node) string {
	if node == nil {
		return ""
	}
	if node.Type(run.lang) == kindIdentifier {
		return run.text(node)
	}
	for idx := range node.NamedChildCount() {
		if name := run.firstName(node.NamedChild(idx)); name != "" {
			return name
		}
	}
	return ""
}

func (run *scan) enterLoop(
	stack textalias.Stack[*ts.Node], node *ts.Node,
) textalias.Stack[*ts.Node] {
	stack = pushScope(stack)
	run.hideTargets(topScope(stack), node.ChildByFieldName("left", run.lang))
	return stack
}

func (run *scan) recordAssign(stack textalias.Stack[*ts.Node], node *ts.Node) {
	scope := topScope(stack)
	if scope == nil {
		return
	}
	left := node.ChildByFieldName("left", run.lang)
	right := node.ChildByFieldName("right", run.lang)
	if left != nil && right != nil && left.Type(run.lang) == kindIdentifier {
		scope.Assign(run.text(left), right, textalias.Span{
			From: int(node.StartByte()), To: int(node.EndByte()),
		})
		return
	}
	run.hideTargets(scope, left)
}

func (run *scan) recordNamed(stack textalias.Stack[*ts.Node], node *ts.Node) {
	scope := topScope(stack)
	if scope == nil {
		return
	}
	name := node.ChildByFieldName("name", run.lang)
	value := node.ChildByFieldName("value", run.lang)
	if name == nil || value == nil || name.Type(run.lang) != kindIdentifier {
		return
	}
	scope.Assign(run.text(name), value, textalias.Span{
		From: int(node.StartByte()), To: int(node.EndByte()),
	})
}

func (run *scan) hideTargets(scope *textalias.Scope[*ts.Node], target *ts.Node) {
	if scope == nil || target == nil {
		return
	}
	for _, name := range run.targetNames(target) {
		scope.Hide(name, textalias.Span{})
	}
}

func (run *scan) targetNames(node *ts.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type(run.lang) {
	case kindIdentifier:
		if name := run.text(node); name != "_" {
			return []string{name}
		}
		return nil
	case "attribute", "subscript":
		return nil
	}
	var names []string
	for idx := range node.NamedChildCount() {
		names = append(names, run.targetNames(node.NamedChild(idx))...)
	}
	return names
}
