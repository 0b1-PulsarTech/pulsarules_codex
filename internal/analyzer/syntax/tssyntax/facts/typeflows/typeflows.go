package typeflows

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/shapes"
)

const Caps = syntax.CapTypeFlows

type collector struct {
	scope *shapes.Scope
	flows []syntax.TypeFlow
	visit ast.Visitor
}

func Collect(root *ast.SourceFile, text string) []syntax.TypeFlow {
	found := &collector{scope: shapes.NewScope(root.AsNode().Statements(), text)}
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
	return found.flows
}

func (found *collector) declaration(node *ast.Node) {
	switch node.Kind {
	case ast.KindFunctionDeclaration:
		if node.Name() != nil {
			found.function(funcSite{decl: node, fn: node, name: node.Name().Text()})
		}
	case ast.KindVariableDeclaration:
		if fn := boundFunction(node); fn != nil && node.Name().Kind == ast.KindIdentifier {
			found.function(funcSite{decl: node, fn: fn, name: node.Name().Text()})
		}
	case ast.KindMethodDeclaration, ast.KindConstructor:
		found.member(node, node)
	case ast.KindPropertyDeclaration:
		found.member(node, boundFunction(node))
	case ast.KindMethodSignature:
		found.port(node)
	}
}

func boundFunction(node *ast.Node) *ast.Node {
	init := node.Initializer()
	for init != nil && init.Kind == ast.KindParenthesizedExpression {
		init = init.Expression()
	}
	if init != nil &&
		(init.Kind == ast.KindArrowFunction || init.Kind == ast.KindFunctionExpression) {
		return init
	}
	return nil
}

func (found *collector) member(decl, fn *ast.Node) {
	owner := decl.Parent
	if fn == nil || owner.Kind != ast.KindClassDeclaration || owner.Name() == nil {
		return
	}
	site := funcSite{decl: decl, fn: fn, name: "constructor", owner: owner}
	if decl.Kind != ast.KindConstructor {
		if decl.Name().Kind == ast.KindComputedPropertyName {
			return
		}
		site.name = decl.Name().Text()
	}
	found.function(site)
}

func (found *collector) port(node *ast.Node) {
	owner := node.Parent
	if owner.Kind != ast.KindInterfaceDeclaration ||
		node.Name().Kind == ast.KindComputedPropertyName {
		return
	}
	scope := found.scope.With(slices.Concat(owner.TypeParameters(), node.TypeParameters()))
	name := owner.Name().Text() + "." + node.Name().Text()
	found.add(syntax.TypeFlow{
		Func:    name,
		Line:    found.scope.Line(node),
		Port:    true,
		Inputs:  scope.Refs(paramTypes(node)...),
		Outputs: scope.Refs(node.Type()),
	})
}

func paramTypes(fn *ast.Node) []*ast.Node {
	params := fn.Parameters()
	types := make([]*ast.Node, 0, len(params))
	for _, param := range params {
		types = append(types, param.Type())
	}
	return types
}
