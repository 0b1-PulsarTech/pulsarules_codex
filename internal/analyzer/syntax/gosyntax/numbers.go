package gosyntax

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func numbers(fset *token.FileSet, file *ast.File) []syntax.Number {
	var found []syntax.Number
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			found = append(found, funcNumbers(fset, file, fn)...)
		}
	}
	return found
}

func funcNumbers(fset *token.FileSet, file *ast.File, fn *ast.FuncDecl) []syntax.Number {
	var found []syntax.Number
	// ast.Inspect visits a call before its arguments, so an exemption is marked in time.
	exempt := map[token.Pos]bool{}
	ast.Inspect(fn, func(node ast.Node) bool {
		if gen, ok := node.(*ast.GenDecl); ok && gen.Tok == token.CONST {
			return false
		}
		if call, ok := node.(*ast.CallExpr); ok {
			markBitSizeArg(file, call, exempt)
			return true
		}
		lit, ok := node.(*ast.BasicLit)
		if !ok || (lit.Kind != token.INT && lit.Kind != token.FLOAT) {
			return true
		}
		if exempt[lit.Pos()] || isOctalModeLiteral(lit.Value) {
			return true
		}
		found = append(found, syntax.Number{
			Value: lit.Value, Func: fn.Name.Name, Line: lineOf(fset, lit.Pos()),
		})
		return true
	})
	return found
}

func isOctalModeLiteral(value string) bool {
	return strings.HasPrefix(value, "0o") || strings.HasPrefix(value, "0O")
}

func markBitSizeArg(file *ast.File, call *ast.CallExpr, exempt map[token.Pos]bool) {
	if !goast.PkgCall(file, call, "strconv", "ParseInt", "ParseUint", "ParseFloat") {
		return
	}
	if len(call.Args) == 0 {
		return
	}
	// Only the last argument slot is exempt: the same literal elsewhere still flags.
	if lit, ok := call.Args[len(call.Args)-1].(*ast.BasicLit); ok {
		exempt[lit.Pos()] = true
	}
}
