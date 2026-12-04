package calls

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) escapes(node *ast.Node) {
	switch node.Kind {
	case ast.KindReturnStatement, ast.KindYieldExpression:
		run.escape(node.Expression())
	case ast.KindVariableDeclaration, ast.KindPropertyAssignment:
		run.escape(node.Initializer())
	case ast.KindShorthandPropertyAssignment:
		run.escape(node.Name())
	case ast.KindArrowFunction:
		run.escape(node.Body())
	case ast.KindArrayLiteralExpression:
		for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
			run.escape(element)
		}
	case ast.KindBinaryExpression:
		if binary := node.AsBinaryExpression(); binary.OperatorToken.Kind == ast.KindEqualsToken {
			run.escape(binary.Right)
		}
	}
}

func (run *scan) escape(expr *ast.Node) {
	if expr == nil || expr.Kind != ast.KindIdentifier {
		return
	}
	run.facts.Escapes = append(run.facts.Escapes, syntax.Escape{
		Line: run.lineAt(expr.Pos()), Name: expr.Text(),
	})
}

func (run *scan) targets(call *ast.Node) []string {
	parent := call.Parent
	if parent == nil {
		return nil
	}
	switch parent.Kind {
	case ast.KindVariableDeclaration:
		if parent.Initializer() == call {
			return patternNames(parent.Name())
		}
	case ast.KindBinaryExpression:
		binary := parent.AsBinaryExpression()
		if binary.OperatorToken.Kind == ast.KindEqualsToken && binary.Right == call {
			return patternNames(binary.Left)
		}
	}
	return nil
}

func patternNames(pattern *ast.Node) []string {
	var names []string
	var elements []*ast.Node
	switch pattern.Kind {
	case ast.KindArrayBindingPattern, ast.KindObjectBindingPattern:
		elements = pattern.AsBindingPattern().Elements.Nodes
	case ast.KindArrayLiteralExpression:
		elements = pattern.AsArrayLiteralExpression().Elements.Nodes
	default:
		return nil
	}
	for _, element := range elements {
		name := element
		if element.Kind == ast.KindBindingElement {
			name = element.Name()
		}
		if name != nil && name.Kind == ast.KindIdentifier {
			names = append(names, name.Text())
		}
	}
	return names
}
