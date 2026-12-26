package nilguards

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapNilGuards

type scan struct {
	fset  *token.FileSet
	owner string
	found []syntax.NilGuard
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.NilGuard {
	run := &scan{fset: fset}
	for _, decl := range file.Decls {
		run.owner = ""
		if fn, ok := decl.(*ast.FuncDecl); ok {
			run.owner = receiverName(fn)
		}
		ast.Inspect(decl, func(node ast.Node) bool {
			switch typed := node.(type) {
			case *ast.IfStmt:
				run.guarded(typed)
			case *ast.BlockStmt:
				run.returnedEarly(typed.List)
			case *ast.CaseClause:
				run.returnedEarly(typed.Body)
			}
			return true
		})
	}
	return run.found
}

func receiverName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return ""
	}
	return fn.Recv.List[0].Names[0].Name
}

func (run *scan) guarded(stmt *ast.IfStmt) {
	run.calls(stmt, compared(stmt.Cond, token.NEQ, token.LAND), stmt.Body)
	if stmt.Else != nil {
		run.calls(stmt, compared(stmt.Cond, token.EQL, token.LOR), stmt.Else)
	}
}

func (run *scan) returnedEarly(list []ast.Stmt) {
	for idx, stmt := range list {
		branch, ok := stmt.(*ast.IfStmt)
		if !ok || branch.Else != nil || !leavesBare(branch.Body) {
			continue
		}
		rest := &ast.BlockStmt{List: list[idx+1:]}
		run.calls(branch, compared(branch.Cond, token.EQL, token.LOR), rest)
	}
}

func leavesBare(body *ast.BlockStmt) bool {
	if len(body.List) != 1 {
		return false
	}
	switch stmt := body.List[0].(type) {
	case *ast.ReturnStmt:
		return len(stmt.Results) == 0
	case *ast.BranchStmt:
		return stmt.Tok == token.CONTINUE || stmt.Tok == token.BREAK
	}
	return false
}

func (run *scan) calls(guard *ast.IfStmt, operands []string, body ast.Node) {
	for _, operand := range operands {
		method := calledOn(body, operand)
		// A method that checks its own receiver is the stub, not a guard around one.
		if method == "" || operand == run.owner {
			continue
		}
		run.found = append(run.found, syntax.NilGuard{
			Line: run.fset.Position(guard.Pos()).Line, Operand: operand, Method: method,
		})
	}
}

func compared(cond ast.Expr, equality, join token.Token) []string {
	binary, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return nil
	}
	if binary.Op == join {
		return slices.Concat(
			compared(binary.X, equality, join), compared(binary.Y, equality, join),
		)
	}
	if binary.Op != equality {
		return nil
	}
	left, right := ast.Unparen(binary.X), ast.Unparen(binary.Y)
	if isNil(left) {
		left, right = right, left
	}
	if !isNil(right) {
		return nil
	}
	return []string{types.ExprString(left)}
}

func isNil(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == "nil"
}

func calledOn(body ast.Node, operand string) string {
	var method string
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || method != "" {
			return method == ""
		}
		member, ok := call.Fun.(*ast.SelectorExpr)
		if ok && types.ExprString(member.X) == operand {
			method = member.Sel.Name
		}
		return true
	})
	return method
}
