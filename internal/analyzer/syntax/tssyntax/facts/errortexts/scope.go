package errortexts

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

func (run *scan) enterFunction(
	stack textalias.Stack[*ast.Node], node *ast.Node,
) textalias.Stack[*ast.Node] {
	stack = stack.Push()
	scope := stack.Top()
	for _, param := range node.Parameters() {
		hideNames(scope, param.Name())
	}
	return stack
}

func bindingNames(node *ast.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindIdentifier:
		if node.Text() == "_" || node.Text() == "this" {
			return nil
		}
		return []string{node.Text()}
	case ast.KindBindingElement:
		return bindingNames(node.Name())
	case ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
		var names []string
		for _, element := range node.AsBindingPattern().Elements.Nodes {
			names = append(names, bindingNames(element)...)
		}
		return names
	case ast.KindArrayLiteralExpression:
		var names []string
		for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
			names = append(names, bindingNames(element)...)
		}
		return names
	}
	return nil
}

func hideNames(scope textalias.Scope[*ast.Node], node *ast.Node) {
	for _, name := range bindingNames(node) {
		scope.Hide(name, node.End())
	}
}

func hideDeclarationNames(scope textalias.Scope[*ast.Node], list *ast.Node) {
	for _, decl := range list.AsVariableDeclarationList().Declarations.Nodes {
		if decl.Kind != ast.KindVariableDeclaration {
			continue
		}
		hideNames(scope, decl.Name())
	}
}

func (run *scan) recordBinding(
	node *ast.Node, stack textalias.Stack[*ast.Node],
) {
	scope := stack.Top()
	switch node.Kind {
	case ast.KindVariableDeclarationList:
		run.recordVariableList(scope, node)
	case ast.KindBinaryExpression:
		run.recordAssign(scope, node)
	}
}

func (run *scan) recordVariableList(
	scope textalias.Scope[*ast.Node], list *ast.Node,
) {
	isConst := list.Flags&ast.NodeFlagsConst != 0
	for _, decl := range list.AsVariableDeclarationList().Declarations.Nodes {
		if decl.Kind != ast.KindVariableDeclaration {
			continue
		}
		name, init := decl.Name(), decl.Initializer()
		if name == nil {
			continue
		}
		if init != nil && isConst {
			if _, known := plainStringLiteral(init); known {
				continue
			}
		}
		if name.Kind == ast.KindIdentifier && init != nil {
			scope.Assign(name.Text(), init, decl.End())
			continue
		}
		hideNames(scope, name)
	}
}

func (run *scan) recordAssign(scope textalias.Scope[*ast.Node], node *ast.Node) {
	binary := node.AsBinaryExpression()
	op := binary.OperatorToken.Kind
	if !ast.IsAssignmentOperator(op) {
		return
	}
	left, right := binary.Left, binary.Right
	direct := op == ast.KindEqualsToken && left.Kind == ast.KindIdentifier
	if direct {
		scope.Assign(left.Text(), right, node.End())
		return
	}
	hideNames(scope, left)
}
