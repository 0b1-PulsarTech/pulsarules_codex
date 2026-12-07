package declarations

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

type uses struct {
	run   *collector
	owner string
	each  ast.Visitor
}

func newUses(run *collector) *uses {
	found := &uses{run: run}
	found.each = func(child *ast.Node) bool {
		found.visit(child)
		return false
	}
	return found
}

func (found *uses) walk(root *ast.Node) {
	root.ForEachChild(found.each)
	found.run.ledger.Settle()
}

func (found *uses) visit(node *ast.Node) {
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	saved := found.owner
	if label, scoped := found.scopeOf(node); scoped {
		found.owner = label
	}
	if node.Kind == ast.KindIdentifier && isUse(node) {
		found.record(node.Text())
	}
	node.ForEachChild(found.each)
	found.owner = saved
}

func (found *uses) record(name string) {
	found.run.ledger.Record(name, found.owner)
}

func (found *uses) scopeOf(node *ast.Node) (string, bool) {
	switch node.Kind {
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindGetAccessor,
		ast.KindSetAccessor:
		return nameOf(node.Name()), true
	case ast.KindConstructor:
		return nameOf(node.Parent.Name()), true
	case ast.KindArrowFunction, ast.KindFunctionExpression:
		return found.boundName(node)
	}
	return "", false
}

func (found *uses) boundName(fn *ast.Node) (string, bool) {
	parent := fn.Parent
	for parent != nil && (parent.Kind == ast.KindParenthesizedExpression ||
		parent.Kind == ast.KindAsExpression || parent.Kind == ast.KindSatisfiesExpression) {
		parent = parent.Parent
	}
	if parent == nil || parent.Kind != ast.KindVariableDeclaration {
		return "", false
	}
	name := nameOf(parent.Name())
	return name, found.run.ledger.IsOwner(name)
}

func nameOf(name *ast.Node) string {
	if name == nil || name.Kind != ast.KindIdentifier {
		return ""
	}
	return name.Text()
}

func isUse(node *ast.Node) bool {
	parent := node.Parent
	if parent == nil {
		return true
	}
	switch parent.Kind {
	case ast.KindShorthandPropertyAssignment:
		return true
	case ast.KindQualifiedName:
		return parent.AsQualifiedName().Right != node
	case ast.KindBindingElement:
		return parent.AsBindingElement().PropertyName != node && parent.Name() != node
	case ast.KindLabeledStatement, ast.KindBreakStatement, ast.KindContinueStatement:
		return false
	}
	return parent.Name() != node
}
