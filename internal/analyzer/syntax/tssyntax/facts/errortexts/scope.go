package errortexts

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

func pushScope(stack textalias.Stack[*ast.Node]) textalias.Stack[*ast.Node] {
	return append(slices.Clone(stack), &textalias.Scope[*ast.Node]{})
}

func topScope(stack textalias.Stack[*ast.Node]) *textalias.Scope[*ast.Node] {
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

func spanOf(node *ast.Node) textalias.Span {
	return textalias.Span{From: node.Pos(), To: node.End()}
}

func (run *scan) enterFunction(
	stack textalias.Stack[*ast.Node], node *ast.Node,
) textalias.Stack[*ast.Node] {
	stack = pushScope(stack)
	scope := topScope(stack)
	for _, param := range node.Parameters() {
		for _, name := range bindingNames(param.Name()) {
			scope.Hide(name, textalias.Span{})
		}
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

func hidePatternNames(scope *textalias.Scope[*ast.Node], node *ast.Node) {
	for _, name := range bindingNames(node) {
		scope.Hide(name, textalias.Span{})
	}
}

func hideDeclarationNames(scope *textalias.Scope[*ast.Node], list *ast.Node) {
	for _, decl := range list.AsVariableDeclarationList().Declarations.Nodes {
		if decl.Kind != ast.KindVariableDeclaration {
			continue
		}
		for _, name := range bindingNames(decl.Name()) {
			scope.Hide(name, textalias.Span{})
		}
	}
}

func (run *scan) recordBinding(
	node *ast.Node, stack textalias.Stack[*ast.Node],
) {
	scope := topScope(stack)
	if scope == nil {
		return
	}
	switch node.Kind {
	case ast.KindVariableDeclarationList:
		run.recordVariableList(scope, node)
	case ast.KindBinaryExpression:
		run.recordAssign(scope, node)
	}
}

func (run *scan) recordVariableList(
	scope *textalias.Scope[*ast.Node], list *ast.Node,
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
		if name.Kind == ast.KindIdentifier {
			if init != nil {
				scope.Assign(name.Text(), init, spanOf(decl))
			} else {
				scope.Hide(name.Text(), textalias.Span{})
			}
			continue
		}
		for _, bound := range bindingNames(name) {
			scope.Hide(bound, textalias.Span{})
		}
	}
}

func (run *scan) recordAssign(scope *textalias.Scope[*ast.Node], node *ast.Node) {
	binary := node.AsBinaryExpression()
	op := binary.OperatorToken.Kind
	if !ast.IsAssignmentOperator(op) {
		return
	}
	left, right := binary.Left, binary.Right
	direct := op == ast.KindEqualsToken && left.Kind == ast.KindIdentifier &&
		!isChainedAssignment(node)
	if direct {
		scope.Assign(left.Text(), right, spanOf(node))
		return
	}
	if left.Kind == ast.KindIdentifier {
		scope.Hide(left.Text(), textalias.Span{})
		return
	}
	for _, name := range bindingNames(left) {
		scope.Hide(name, textalias.Span{})
	}
}

func isChainedAssignment(node *ast.Node) bool {
	parent := node.Parent
	if parent != nil && parent.Kind == ast.KindBinaryExpression {
		binary := parent.AsBinaryExpression()
		if ast.IsAssignmentOperator(binary.OperatorToken.Kind) && binary.Right == node {
			return true
		}
	}
	binary := node.AsBinaryExpression()
	return binary.Right != nil && binary.Right.Kind == ast.KindBinaryExpression &&
		ast.IsAssignmentOperator(binary.Right.AsBinaryExpression().OperatorToken.Kind)
}
