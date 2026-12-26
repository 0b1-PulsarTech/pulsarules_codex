package dictated

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

func Collect(root *ast.SourceFile) map[*ast.Node]bool {
	run := &scan{
		bindings: map[*ast.Node]bool{},
		dictated: map[*ast.Node]bool{},
	}
	run.walk(root.AsNode(), run.collectBindings)
	run.walk(root.AsNode(), run.markShorthand)
	return run.dictated
}

type scan struct {
	bindings map[*ast.Node]bool
	dictated map[*ast.Node]bool
}

type visitNode func(node *ast.Node)

type bindingOrigin uint8

const (
	plainBinding bindingOrigin = iota
	fieldBinding
)

func (run *scan) walk(root *ast.Node, visit visitNode) {
	stack := appendChildren(nil, root)
	for len(stack) > 0 {
		last := len(stack) - 1
		node := stack[last]
		stack = stack[:last]
		if node.Flags&ast.NodeFlagsReparsed != 0 {
			continue
		}
		visit(node)
		stack = appendChildren(stack, node)
	}
}

func appendChildren(stack []*ast.Node, node *ast.Node) []*ast.Node {
	node.ForEachChild(func(child *ast.Node) bool {
		stack = append(stack, child)
		return false
	})
	return stack
}

func (run *scan) collectBindings(node *ast.Node) {
	switch node.Kind {
	case ast.KindVariableDeclaration:
		origin := fieldBinding
		if propsCall(node.Initializer()) {
			origin = plainBinding
		}
		run.collectBinding(node.Name(), origin)
	case ast.KindParameter:
		if !isThisParam(node) {
			run.collectBinding(node.Name(), fieldBinding)
		}
	}
}

func (run *scan) collectBinding(name *ast.Node, origin bindingOrigin) {
	if name == nil {
		return
	}
	switch name.Kind {
	case ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
		for _, element := range name.Elements() {
			if element.Kind != ast.KindBindingElement {
				continue
			}
			elem := element.AsBindingElement()
			child := elem.Name()
			if child == nil {
				continue
			}
			if isPattern(child) {
				run.collectBinding(child, origin)
				continue
			}
			run.bindings[child] = true
			switch origin {
			case plainBinding:
				continue
			case fieldBinding:
				if unrenamedObjectField(name, elem) {
					run.dictated[child] = true
				}
			}
		}
	default:
		run.bindings[name] = true
	}
}

func isPattern(node *ast.Node) bool {
	return node.Kind == ast.KindObjectBindingPattern || node.Kind == ast.KindArrayBindingPattern
}

func unrenamedObjectField(pattern *ast.Node, elem *ast.BindingElement) bool {
	return pattern.Kind == ast.KindObjectBindingPattern &&
		elem.PropertyName == nil && elem.DotDotDotToken == nil
}

func isThisParam(param *ast.Node) bool {
	name := param.Name()
	return name != nil && name.Kind == ast.KindIdentifier && name.Text() == "this"
}

func propsCall(initializer *ast.Node) bool {
	if initializer == nil || initializer.Kind != ast.KindCallExpression {
		return false
	}
	callee := initializer.Expression()
	return callee != nil && callee.Kind == ast.KindIdentifier && callee.Text() == "$props"
}

func (run *scan) markShorthand(node *ast.Node) {
	if node.Kind != ast.KindShorthandPropertyAssignment {
		return
	}
	name := node.Name()
	if name == nil || name.Kind != ast.KindIdentifier {
		return
	}
	declaration := declarationNamed(node, name.Text())
	if declaration == nil || !run.bindings[declaration] || chosenByCode(declaration) {
		return
	}
	run.dictated[declaration] = true
}
