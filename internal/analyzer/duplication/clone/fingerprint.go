package clone

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"strings"
)

func countStatements(body *ast.BlockStmt) int {
	count := 0
	ast.Inspect(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.EmptyStmt:
			return true
		case ast.Stmt:
			count++
		}
		return true
	})
	return count
}

func fingerprint(fn *ast.FuncDecl) string {
	var shape strings.Builder
	// Positions and comments are never written, so only shape, names and literals decide equality.
	for _, root := range []ast.Node{fn.Type, fn.Body} {
		ast.Inspect(root, func(node ast.Node) bool {
			shape.WriteString(describeNode(node))
			return true
		})
	}
	sum := sha256.Sum256([]byte(shape.String()))
	return string(sum[:])
}

func describeNode(node ast.Node) string {
	switch typed := node.(type) {
	case nil:
		return ")"
	case *ast.Ident:
		return "(ident " + typed.Name
	case *ast.BasicLit:
		return fmt.Sprint("(lit ", typed.Kind, typed.Value)
	}
	return fmt.Sprintf("(%T%v", node, operator(node))
}

func operator(node ast.Node) any {
	switch typed := node.(type) {
	case *ast.BinaryExpr:
		return typed.Op
	case *ast.UnaryExpr:
		return typed.Op
	case *ast.AssignStmt:
		return typed.Tok
	case *ast.IncDecStmt:
		return typed.Tok
	case *ast.BranchStmt:
		return typed.Tok
	case *ast.GenDecl:
		return typed.Tok
	case *ast.RangeStmt:
		return typed.Tok
	case *ast.ChanType:
		return typed.Dir
	}
	return ""
}
