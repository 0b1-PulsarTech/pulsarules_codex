package scopes

import (
	"go/ast"
	"go/token"
)

func (run *walker) control(stmt ast.Stmt) {
	switch typed := stmt.(type) {
	case *ast.IfStmt:
		run.ifStmt(typed)
	case *ast.ForStmt:
		run.scoped(typed.Pos(), func() {
			run.optional(typed.Init)
			run.optionalExpr(typed.Cond)
			run.optional(typed.Post)
			run.block(typed.Body)
		})
	case *ast.RangeStmt:
		run.scoped(typed.Pos(), func() { run.rangeStmt(typed) })
	case *ast.SwitchStmt:
		run.scoped(typed.Pos(), func() {
			run.optional(typed.Init)
			run.optionalExpr(typed.Tag)
			run.clauses(typed.Body)
		})
	case *ast.TypeSwitchStmt:
		run.scoped(typed.Pos(), func() { run.typeSwitch(typed) })
	case *ast.SelectStmt:
		run.scoped(typed.Pos(), func() { run.clauses(typed.Body) })
	default:
		run.literals(stmt)
	}
}

func (run *walker) optional(stmt ast.Stmt) {
	if stmt != nil {
		run.stmt(stmt)
	}
}

func (run *walker) ifStmt(ifStmt *ast.IfStmt) {
	run.scoped(ifStmt.Pos(), func() {
		run.optional(ifStmt.Init)
		run.optionalExpr(ifStmt.Cond)
		run.block(ifStmt.Body)
		run.optional(ifStmt.Else)
	})
}

func (run *walker) rangeStmt(rangeStmt *ast.RangeStmt) {
	run.literals(rangeStmt.X)
	if rangeStmt.Tok == token.DEFINE {
		run.declareIfIdent(rangeStmt.Key)
		run.declareIfIdent(rangeStmt.Value)
	}
	run.block(rangeStmt.Body)
}

func (run *walker) typeSwitch(typeSwitch *ast.TypeSwitchStmt) {
	run.optional(typeSwitch.Init)
	run.literals(typeSwitch.Assign)
	if assign, ok := typeSwitch.Assign.(*ast.AssignStmt); ok && assign.Tok == token.DEFINE {
		run.declareIfIdent(assign.Lhs[0])
	}
	run.clauses(typeSwitch.Body)
}

func (run *walker) clauses(body *ast.BlockStmt) {
	if body != nil {
		run.stmts(body.List)
	}
}
