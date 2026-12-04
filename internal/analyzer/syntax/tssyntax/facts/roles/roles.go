package roles

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapNameRoles | syntax.CapTypeDerived

func IsJudgedSite(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindGetAccessor,
		ast.KindSetAccessor, ast.KindClassDeclaration, ast.KindInterfaceDeclaration,
		ast.KindTypeAliasDeclaration, ast.KindEnumDeclaration, ast.KindModuleDeclaration,
		ast.KindEnumMember, ast.KindVariableDeclaration:
		return true
	case ast.KindParameter:
		return node.Parent != nil && ownsParameters(node.Parent.Kind)
	}
	return false
}

func ownsParameters(kind ast.Kind) bool {
	switch kind {
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindConstructor,
		ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

func DerivedTypes(node *ast.Node) []string {
	name := node.Name()
	if name == nil || name.Kind != ast.KindIdentifier {
		return nil
	}
	switch node.Kind {
	case ast.KindVariableDeclaration:
		return []string{typeNameOf(node.Type()), builtTypeOf(node.Initializer())}
	case ast.KindParameter:
		return []string{typeNameOf(node.Type())}
	}
	return nil
}

func typeNameOf(typed *ast.Node) string {
	if typed == nil {
		return ""
	}
	switch typed.Kind {
	case ast.KindTypeReference:
		return entityName(typed.AsTypeReferenceNode().TypeName)
	case ast.KindArrayType:
		return typeNameOf(typed.AsArrayTypeNode().ElementType)
	}
	return ""
}

func builtTypeOf(expr *ast.Node) string {
	if expr == nil {
		return ""
	}
	switch expr.Kind {
	case ast.KindAwaitExpression, ast.KindParenthesizedExpression:
		return builtTypeOf(expr.Expression())
	case ast.KindNewExpression, ast.KindCallExpression:
		return entityName(expr.Expression())
	}
	return ""
}

func entityName(node *ast.Node) string {
	if node == nil {
		return ""
	}
	switch node.Kind {
	case ast.KindIdentifier:
		return node.Text()
	case ast.KindQualifiedName:
		return node.AsQualifiedName().Right.Text()
	case ast.KindPropertyAccessExpression:
		return node.Name().Text()
	}
	return ""
}
