package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = syntax.CapFingerprint

func Annotate(_ *token.FileSet, file *ast.File, funcs []syntax.Function) {
	next := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		if next >= len(funcs) {
			return
		}
		funcs[next].Fingerprint = shapeHash(fn)
		funcs[next].Statements = countStatements(fn.Body)
		next++
	}
}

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

func shapeHash(fn *ast.FuncDecl) string {
	var shape strings.Builder
	// Positions and comments are never written, so only shape, names and literals decide equality.
	for _, root := range []ast.Node{fn.Type, fn.Body} {
		ast.Inspect(root, func(node ast.Node) bool {
			shape.WriteString(describeNode(node))
			return true
		})
	}
	sum := sha256.Sum256([]byte(shape.String()))
	return hex.EncodeToString(sum[:])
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
