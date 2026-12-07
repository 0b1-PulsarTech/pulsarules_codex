package shapes

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapShapes

func Collect(root *ast.SourceFile, text string) []syntax.Shape {
	found := &collector{scope: NewScope(root.AsNode().Statements(), text)}
	found.visit = func(node *ast.Node) bool {
		// The parser appends cloned CommonJS export nodes to a JS file's statements.
		if node.Flags&ast.NodeFlagsReparsed != 0 {
			return false
		}
		found.declaration(node)
		node.ForEachChild(found.visit)
		return false
	}
	root.AsNode().ForEachChild(found.visit)
	return found.shapes
}

type collector struct {
	scope  *Scope
	shapes []syntax.Shape
	visit  ast.Visitor
}

func (found *collector) declaration(node *ast.Node) {
	switch node.Kind {
	case ast.KindInterfaceDeclaration:
		found.interfaceShape(node)
	case ast.KindClassDeclaration:
		found.classShape(node)
	case ast.KindTypeAliasDeclaration:
		found.aliasShape(node)
	}
}

func (found *collector) shape(node *ast.Node, kind syntax.ShapeKind, fields []syntax.ShapeField) {
	found.shapes = append(found.shapes, syntax.Shape{
		Name: node.Name().Text(), Line: found.scope.Line(node), EndLine: found.scope.EndLine(node),
		Kind: kind, Fields: fields,
	})
}

func (found *collector) interfaceShape(node *ast.Node) {
	scope := found.scope.With(node.TypeParameters())
	fields := scope.heritage(node.AsInterfaceDeclaration().HeritageClauses)
	for _, member := range node.Members() {
		fields = scope.appendMember(fields, member)
	}
	found.shape(node, syntax.ShapeInterface, fields)
}

func (found *collector) aliasShape(node *ast.Node) {
	scope := found.scope.With(node.TypeParameters())
	fields, ok := scope.aliasFields(node.Type())
	if ok {
		found.shape(node, syntax.ShapeInterface, fields)
	}
}

func (found *collector) classShape(node *ast.Node) {
	if node.Name() == nil {
		return
	}
	scope := found.scope.With(node.TypeParameters())
	fields := scope.heritage(node.AsClassDeclaration().HeritageClauses)
	for _, member := range node.Members() {
		fields = scope.appendMember(fields, member)
	}
	found.shape(node, syntax.ShapeClass, fields)
}
