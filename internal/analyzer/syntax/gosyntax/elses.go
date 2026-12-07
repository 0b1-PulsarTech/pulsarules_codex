package gosyntax

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func elses(fset *token.FileSet, file *ast.File) []syntax.Else {
	// The block walker skips case clauses and closures, so only its else blocks carry an exit.
	reached := map[*ast.BlockStmt]syntax.Exit{}
	goast.WalkFile(file, goast.Visitor{Else: func(block *ast.BlockStmt) {
		reached[block] = bodyExit(fset, block)
	}})
	var found []syntax.Else
	ast.Inspect(file, func(node ast.Node) bool {
		stmt, ok := node.(*ast.IfStmt)
		if !ok || stmt.Else == nil {
			return true
		}
		item := syntax.Else{Line: lineOf(fset, stmt.Else.Pos())}
		if block, isBlock := stmt.Else.(*ast.BlockStmt); isBlock {
			item.Exit = reached[block]
		}
		found = append(found, item)
		return true
	})
	return found
}

func bodyExit(fset *token.FileSet, block *ast.BlockStmt) syntax.Exit {
	for _, stmt := range block.List {
		if exit, ok := stmtExit(fset, stmt); ok {
			return exit
		}
	}
	return syntax.Exit{}
}

func stmtExit(fset *token.FileSet, stmt ast.Stmt) (syntax.Exit, bool) {
	exit := syntax.Exit{Line: lineOf(fset, stmt.Pos())}
	switch typed := stmt.(type) {
	case *ast.ReturnStmt:
		exit.Kind, exit.Token = syntax.ExitReturn, "return"
	case *ast.ExprStmt:
		if !isPanicCall(typed.X) {
			return syntax.Exit{}, false
		}
		exit.Kind, exit.Token = syntax.ExitPanic, "panic"
	case *ast.ForStmt, *ast.RangeStmt:
		exit.Kind, exit.Token = syntax.ExitLoop, "for"
	case *ast.BranchStmt:
		exit.Kind, exit.Token = syntax.ExitBranch, typed.Tok.String()
	default:
		return syntax.Exit{}, false
	}
	return exit, true
}

func isPanicCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, isIdent := call.Fun.(*ast.Ident)
	return isIdent && ident.Name == "panic"
}

func panics(fset *token.FileSet, file *ast.File) []syntax.Throw {
	var found []syntax.Throw
	ast.Inspect(file, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && isPanicCall(call) {
			found = append(found, syntax.Throw{
				Line: lineOf(fset, call.Pos()), Kind: syntax.ThrowPanic, Type: "panic",
			})
		}
		return true
	})
	return found
}
