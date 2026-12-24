package iftrees

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.IfTree
}

func Collect(root *ast.SourceFile, text string) []syntax.IfTree {
	run := &scan{text: text, lines: tsparse.NewLines(text)}
	run.search(root.AsNode())
	return run.found
}

func (run *scan) search(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	if ast.IsFunctionLike(node) {
		run.inFunction(node)
		return
	}
	node.ForEachChild(func(child *ast.Node) bool {
		run.search(child)
		return false
	})
}

func (run *scan) inFunction(node *ast.Node) {
	node.ForEachChild(func(child *ast.Node) bool {
		if child.Kind != ast.KindIfStatement {
			run.inFunction(child)
			return false
		}
		tree := syntax.IfTree{Line: run.lines.Of(scanner.SkipTrivia(run.text, child.Pos()))}
		grow(&tree, child, 0)
		run.found = append(run.found, tree)
		return false
	})
}

func grow(tree *syntax.IfTree, node *ast.Node, depth int) {
	branch := node.AsIfStatement()
	nested(tree, branch.ThenStatement, depth+1)
	switch other := branch.ElseStatement; {
	case other == nil:
	case other.Kind == ast.KindIfStatement:
		tree.ElseArms++
		grow(tree, other, depth)
	default:
		tree.ElseArms++
		nested(tree, other, depth+1)
	}
}

func nested(tree *syntax.IfTree, node *ast.Node, depth int) {
	if node.Kind == ast.KindIfStatement {
		tree.NestedDepths = append(tree.NestedDepths, depth)
		grow(tree, node, depth)
		return
	}
	node.ForEachChild(func(child *ast.Node) bool {
		nested(tree, child, depth)
		return false
	})
}
