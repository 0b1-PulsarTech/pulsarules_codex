package shapes

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func isCollectionName(name string) bool {
	switch name {
	case "Array", "ReadonlyArray", "Map", "Set", "ReadonlyMap", "ReadonlySet", "WeakMap",
		"WeakSet", "Record":
		return true
	}
	return false
}

func (scope *Scope) Kind(node *ast.Node) syntax.TypeKind {
	switch node.Kind {
	case ast.KindParenthesizedType, ast.KindTypeOperator:
		return scope.Kind(node.Type())
	case ast.KindStringKeyword, ast.KindNumberKeyword, ast.KindBooleanKeyword,
		ast.KindBigIntKeyword, ast.KindSymbolKeyword, ast.KindLiteralType:
		return syntax.KindBasic
	case ast.KindAnyKeyword, ast.KindUnknownKeyword, ast.KindTypeLiteral:
		return syntax.KindInterface
	case ast.KindFunctionType, ast.KindConstructorType:
		return syntax.KindFunc
	case ast.KindArrayType, ast.KindTupleType:
		return syntax.KindCollection
	case ast.KindUnionType:
		return scope.unionKind(node)
	case ast.KindTypeReference:
		return scope.referenceKind(node)
	}
	return syntax.KindOther
}

func (scope *Scope) unionKind(node *ast.Node) syntax.TypeKind {
	var kept []*ast.Node
	for _, member := range node.AsUnionTypeNode().Types.Nodes {
		if !isAbsent(member) {
			kept = append(kept, member)
		}
	}
	if len(kept) == 1 {
		return scope.Kind(kept[0])
	}
	if len(kept) > 1 && !slices.ContainsFunc(kept, notLiteral) {
		return syntax.KindBasic
	}
	return syntax.KindOther
}

func notLiteral(node *ast.Node) bool { return node.Kind != ast.KindLiteralType }

func isAbsent(node *ast.Node) bool {
	if node.Kind == ast.KindUndefinedKeyword {
		return true
	}
	return node.Kind == ast.KindLiteralType &&
		node.AsLiteralTypeNode().Literal.Kind == ast.KindNullKeyword
}

func (scope *Scope) referenceKind(node *ast.Node) syntax.TypeKind {
	name := node.AsTypeReferenceNode().TypeName
	if name.Kind != ast.KindIdentifier {
		return syntax.KindNamed
	}
	switch {
	case scope.skip[name.Text()]:
		return syntax.KindOther
	case isCollectionName(name.Text()):
		return syntax.KindCollection
	}
	return syntax.KindNamed
}

func (scope *Scope) Refs(nodes ...*ast.Node) []syntax.TypeRef {
	var refs []syntax.TypeRef
	var visit ast.Visitor
	visit = func(node *ast.Node) bool {
		switch node.Kind {
		case ast.KindTypeQuery:
			return false
		case ast.KindTypeReference:
			refs = scope.add(refs, node.AsTypeReferenceNode().TypeName)
		case ast.KindExpressionWithTypeArguments:
			refs = scope.add(refs, node.Expression())
		}
		node.ForEachChild(visit)
		return false
	}
	for _, node := range nodes {
		if node != nil {
			visit(node)
		}
	}
	return refs
}

func (scope *Scope) add(refs []syntax.TypeRef, name *ast.Node) []syntax.TypeRef {
	ref, ok := scope.Resolve(name)
	if !ok || slices.Contains(refs, ref) {
		return refs
	}
	return append(refs, ref)
}

func (scope *Scope) Resolve(name *ast.Node) (syntax.TypeRef, bool) {
	switch name.Kind {
	case ast.KindIdentifier:
		return scope.bare(name.Text())
	case ast.KindQualifiedName:
		return scope.qualified(name.AsQualifiedName().Left, name.AsQualifiedName().Right)
	case ast.KindPropertyAccessExpression:
		return scope.qualified(name.Expression(), name.Name())
	}
	return syntax.TypeRef{}, false
}

func (scope *Scope) bare(name string) (syntax.TypeRef, bool) {
	if name == "const" || scope.skip[name] {
		return syntax.TypeRef{}, false
	}
	if bound, imported := scope.imports[name]; imported {
		return syntax.TypeRef{Package: bound.spec, Name: bound.name}, bound.name != ""
	}
	return syntax.TypeRef{Name: name}, scope.declared[name]
}

func (scope *Scope) qualified(left, right *ast.Node) (syntax.TypeRef, bool) {
	if left.Kind != ast.KindIdentifier {
		return syntax.TypeRef{}, false
	}
	bound, imported := scope.imports[left.Text()]
	if !imported || bound.name != "" {
		return syntax.TypeRef{}, false
	}
	return syntax.TypeRef{Package: bound.spec, Name: right.Text()}, true
}
