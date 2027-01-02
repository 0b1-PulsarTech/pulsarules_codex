package earlyuses

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/calls"
)

type returns struct {
	fset   *token.FileSet
	callee func(*ast.CallExpr) syntax.Call
	decl   *ast.FuncDecl
	named  []ast.Expr
	at     token.Pos
	found  []failures.Outcome
}

func Outcomes(fset *token.FileSet, file *ast.File, funcs []syntax.Function) {
	callee := calls.NewCallee(file)
	// The funcs are the declarations that have a body, in source order.
	next := 0
	for _, decl := range file.Decls {
		fn, isFunc := decl.(*ast.FuncDecl)
		if !isFunc || fn.Body == nil || next >= len(funcs) {
			continue
		}
		if fn.Type.Results.NumFields() > 1 {
			run := &returns{fset: fset, callee: callee, decl: fn}
			for _, field := range fn.Type.Results.List {
				for _, name := range field.Names {
					run.named = append(run.named, name)
				}
			}
			ast.Inspect(fn.Body, run.visit)
			funcs[next].Outcomes = run.found
		}
		next++
	}
}

func (run *returns) visit(node ast.Node) bool {
	switch typed := node.(type) {
	case *ast.FuncLit:
		return false
	case *ast.ReturnStmt:
		run.at = typed.Pos()
		run.found = append(run.found, run.outcome(typed))
	}
	return true
}

func (run *returns) outcome(stmt *ast.ReturnStmt) failures.Outcome {
	exprs := stmt.Results
	if len(exprs) == 0 {
		exprs = run.named
	}
	count := run.decl.Type.Results.NumFields()
	got := failures.Outcome{Line: run.fset.Position(stmt.Pos()).Line}
	// One call spread over several results says nothing about any of them.
	if len(exprs) != count {
		got.Values = slices.Repeat([]failures.ReturnKind{failures.ReturnCall}, count)
		return got
	}
	for at, expr := range exprs {
		if at == count-1 {
			got.Values = append(got.Values, run.errorKind(ast.Unparen(expr)))
			continue
		}
		got.Values = append(got.Values, run.valueKind(ast.Unparen(expr)))
	}
	return got
}
