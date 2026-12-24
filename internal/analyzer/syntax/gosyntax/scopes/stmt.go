package scopes

import (
	"go/ast"
	"go/token"
)

func (run *walker) stmts(list []ast.Stmt) {
	for _, stmt := range list {
		run.stmt(stmt)
	}
}

func (run *walker) stmt(stmt ast.Stmt) {
	switch typed := stmt.(type) {
	case *ast.AssignStmt:
		run.assign(typed)
	case *ast.DeclStmt:
		run.decl(typed.Decl)
	case *ast.BlockStmt:
		run.block(typed)
	case *ast.LabeledStmt:
		run.stmt(typed.Stmt)
	case *ast.CaseClause:
		run.scoped(typed.Pos(), func() {
			run.exprs(typed.List)
			run.stmts(typed.Body)
		})
	case *ast.CommClause:
		run.scoped(typed.Pos(), func() { run.comm(typed) })
	default:
		run.control(stmt)
	}
}

func (run *walker) comm(clause *ast.CommClause) {
	if clause.Comm != nil {
		run.stmt(clause.Comm)
	}
	run.stmts(clause.Body)
}

func (run *walker) block(block *ast.BlockStmt) {
	if block == nil {
		return
	}
	run.scoped(block.Pos(), func() { run.stmts(block.List) })
}

func (run *walker) assign(assign *ast.AssignStmt) {
	run.exprs(assign.Rhs)
	if assign.Tok != token.DEFINE {
		run.exprs(assign.Lhs)
		return
	}
	for _, lhs := range assign.Lhs {
		run.declareIfIdent(lhs)
	}
}

func (run *walker) decl(decl ast.Decl) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok {
		return
	}
	for _, spec := range gen.Specs {
		switch typed := spec.(type) {
		case *ast.ValueSpec:
			run.exprs(typed.Values)
			for _, id := range typed.Names {
				run.declare(id)
			}
		case *ast.TypeSpec:
			run.declare(typed.Name)
		}
	}
}
