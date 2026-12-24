package iftrees

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func Collect(fset *token.FileSet, file *ast.File) []syntax.IfTree {
	var found []syntax.IfTree
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			stmt, isIf := node.(*ast.IfStmt)
			if !isIf {
				return true
			}
			tree := syntax.IfTree{Line: fset.Position(stmt.Pos()).Line}
			grow(&tree, stmt, 0)
			found = append(found, tree)
			return false
		})
	}
	return found
}

func grow(tree *syntax.IfTree, stmt *ast.IfStmt, depth int) {
	nested(tree, stmt.Body, depth+1)
	switch other := stmt.Else.(type) {
	case *ast.IfStmt:
		tree.ElseArms++
		grow(tree, other, depth)
	case *ast.BlockStmt:
		tree.ElseArms++
		nested(tree, other, depth+1)
	}
}

func nested(tree *syntax.IfTree, body *ast.BlockStmt, depth int) {
	ast.Inspect(body, func(node ast.Node) bool {
		stmt, ok := node.(*ast.IfStmt)
		if !ok {
			return true
		}
		tree.NestedDepths = append(tree.NestedDepths, depth)
		grow(tree, stmt, depth)
		return false
	})
}
