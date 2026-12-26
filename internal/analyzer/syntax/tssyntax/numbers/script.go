package numbers

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"
)

type finder struct {
	text  string
	lines tsparse.Lines
	first int
	depth int
	out   []syntax.Number
}

func InScript(root *ast.SourceFile, text string) []syntax.Number {
	return find(root, text, 1, 0)
}

func find(root *ast.SourceFile, text string, firstLine, depth int) []syntax.Number {
	// Go judges function bodies only, so a literal outside every function is not collected.
	search := &finder{
		text: text, lines: tsparse.NewLines(text), first: firstLine, depth: depth,
	}
	root.AsNode().ForEachChild(func(child *ast.Node) bool {
		search.visit(child)
		return false
	})
	return search.out
}

func (search *finder) visit(node *ast.Node) {
	switch {
	case node.Flags&ast.NodeFlagsReparsed != 0, node.Kind == ast.KindLiteralType:
		return
	case node.Kind == ast.KindNumericLiteral:
		if search.depth > 0 {
			search.add(node)
		}
		return
	case isNamedConstant(node):
		return
	}
	if isFunction(node) {
		search.depth++
		defer func() { search.depth-- }()
	}
	node.ForEachChild(func(child *ast.Node) bool {
		search.visit(child)
		return false
	})
}

func isFunction(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindConstructor,
		ast.KindGetAccessor, ast.KindSetAccessor, ast.KindArrowFunction,
		ast.KindFunctionExpression:
		return true
	}
	return false
}

func (search *finder) add(node *ast.Node) {
	start := scanner.SkipTrivia(search.text, node.Pos())
	search.out = append(search.out, syntax.Number{
		Value: search.text[start:node.End()],
		Line:  search.first + search.lines.Of(start) - 1,
	})
}

func isNamedConstant(node *ast.Node) bool {
	if node.Kind != ast.KindVariableDeclaration {
		return false
	}
	list := node.Parent
	name := node.Name()
	return list != nil && list.Flags&ast.NodeFlagsConst != 0 &&
		name != nil && name.Kind == ast.KindIdentifier && isScreaming(name.Text())
}

func isScreaming(name string) bool {
	if name == "" || name[0] < 'A' || name[0] > 'Z' {
		return false
	}
	for _, char := range []byte(name) {
		if (char < 'A' || char > 'Z') && !ascii.IsDigit(char) && char != '_' {
			return false
		}
	}
	return true
}
