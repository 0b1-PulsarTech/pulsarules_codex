package typeflows

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/shapes"
)

func builds(scope *shapes.Scope, body *ast.Node) []syntax.TypeRef {
	var refs []syntax.TypeRef
	var visit ast.Visitor
	visit = func(node *ast.Node) bool {
		switch node.Kind {
		case ast.KindNewExpression:
			if ref, ok := scope.Resolve(node.Expression()); ok {
				refs = merge(refs, []syntax.TypeRef{ref})
			}
		case ast.KindObjectLiteralExpression:
			refs = merge(refs, scope.Refs(contextType(node)))
		}
		node.ForEachChild(visit)
		return false
	}
	visit(body)
	return refs
}

func contextType(literal *ast.Node) *ast.Node {
	child, parent := literal, literal.Parent
	for parent.Kind == ast.KindParenthesizedExpression {
		child, parent = parent, parent.Parent
	}
	switch parent.Kind {
	case ast.KindSatisfiesExpression, ast.KindAsExpression, ast.KindTypeAssertionExpression:
		return parent.Type()
	case ast.KindVariableDeclaration, ast.KindPropertyDeclaration:
		if parent.Initializer() == child {
			return parent.Type()
		}
	case ast.KindArrowFunction:
		if parent.Body() == child {
			return parent.Type()
		}
	case ast.KindReturnStatement:
		return returnType(parent)
	}
	return nil
}

func returnType(node *ast.Node) *ast.Node {
	for current := node.Parent; current != nil; current = current.Parent {
		switch current.Kind {
		case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
			ast.KindMethodDeclaration, ast.KindGetAccessor:
			return current.Type()
		}
	}
	return nil
}
