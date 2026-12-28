package shapes

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (scope *Scope) field(member, name, typed *ast.Node) (syntax.ShapeField, bool) {
	if name == nil || typed == nil || name.Kind == ast.KindComputedPropertyName {
		return syntax.ShapeField{}, false
	}
	text := scope.Text(typed)
	return syntax.ShapeField{
		Name: name.Text(), Type: text, Line: scope.Line(member), Bool: text == "boolean",
		Kind: scope.Kind(typed), Refs: scope.Refs(typed),
		Private: name.Kind == ast.KindPrivateIdentifier || ast.HasSyntacticModifier(
			member, ast.ModifierFlagsPrivate|ast.ModifierFlagsProtected),
	}, true
}

func (scope *Scope) appendMember(fields []syntax.ShapeField, member *ast.Node) []syntax.ShapeField {
	switch member.Kind {
	case ast.KindPropertySignature:
		return scope.appendField(fields, member, member.Name(), member.Type())
	case ast.KindPropertyDeclaration:
		if ast.HasSyntacticModifier(member, ast.ModifierFlagsStatic) {
			return fields
		}
		return scope.appendField(fields, member, member.Name(), member.Type())
	case ast.KindConstructor:
		return scope.appendParameterProperties(fields, member)
	}
	return fields
}

func (scope *Scope) appendField(
	fields []syntax.ShapeField, member, name, typed *ast.Node,
) []syntax.ShapeField {
	if built, ok := scope.field(member, name, typed); ok {
		return append(fields, built)
	}
	return fields
}

func (scope *Scope) appendParameterProperties(
	fields []syntax.ShapeField, constructor *ast.Node,
) []syntax.ShapeField {
	for _, param := range constructor.Parameters() {
		if ast.HasSyntacticModifier(param, ast.ModifierFlagsParameterPropertyModifier) &&
			param.Name().Kind == ast.KindIdentifier {
			fields = scope.appendField(fields, param, param.Name(), param.Type())
		}
	}
	return fields
}

func (scope *Scope) heritage(clauses *ast.NodeList) []syntax.ShapeField {
	if clauses == nil {
		return nil
	}
	var fields []syntax.ShapeField
	for _, clause := range clauses.Nodes {
		if clause.AsHeritageClause().Token != ast.KindExtendsKeyword {
			continue
		}
		for _, base := range clause.AsHeritageClause().Types.Nodes {
			fields = scope.appendEmbedded(fields, base, base.Expression())
		}
	}
	return fields
}

func (scope *Scope) appendEmbedded(
	fields []syntax.ShapeField, node, name *ast.Node,
) []syntax.ShapeField {
	switch name.Kind {
	case ast.KindIdentifier:
		return append(fields, scope.embedded(node, name.Text()))
	case ast.KindPropertyAccessExpression:
		return append(fields, scope.embedded(node, name.Name().Text()))
	}
	return fields
}

func (scope *Scope) embedded(node *ast.Node, name string) syntax.ShapeField {
	return syntax.ShapeField{
		Name: name, Type: scope.Text(node), Line: scope.Line(node), Embedded: true,
		Kind: syntax.KindNamed, Refs: scope.Refs(node),
	}
}

func (scope *Scope) aliasFields(typed *ast.Node) ([]syntax.ShapeField, bool) {
	for typed.Kind == ast.KindParenthesizedType {
		typed = typed.Type()
	}
	switch typed.Kind {
	case ast.KindTypeLiteral:
		return scope.literalFields(typed), true
	case ast.KindIntersectionType:
		var fields []syntax.ShapeField
		for _, part := range typed.AsIntersectionTypeNode().Types.Nodes {
			fields = scope.appendPart(fields, part)
		}
		return fields, true
	}
	return nil, false
}

func (scope *Scope) appendPart(fields []syntax.ShapeField, part *ast.Node) []syntax.ShapeField {
	switch part.Kind {
	case ast.KindTypeLiteral:
		return append(fields, scope.literalFields(part)...)
	case ast.KindTypeReference:
		return scope.appendEmbedded(fields, part, part.AsTypeReferenceNode().TypeName)
	}
	return fields
}

func (scope *Scope) literalFields(literal *ast.Node) []syntax.ShapeField {
	var fields []syntax.ShapeField
	for _, member := range literal.Members() {
		fields = scope.appendMember(fields, member)
	}
	return fields
}
