package earlyuses

import (
	"go/ast"
	"go/token"
)

func (run *reader) block(list []ast.Stmt) {
	run.track.Open()
	for _, stmt := range list {
		run.stmt(stmt)
	}
	run.track.Close()
}

func (run *reader) stmt(node ast.Stmt) {
	switch typed := node.(type) {
	case nil:
	case *ast.BlockStmt:
		run.block(typed.List)
	case *ast.LabeledStmt:
		run.stmt(typed.Stmt)
	case *ast.SelectStmt:
		run.clauses(typed.Body.List)
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
		run.track.Open()
		run.branch(typed)
		run.track.Close()
	default:
		run.unit(typed)
	}
}

func (run *reader) branch(node ast.Stmt) {
	switch typed := node.(type) {
	case *ast.IfStmt:
		run.stmt(typed.Init)
		run.cond(typed.Cond)
		run.block(typed.Body.List)
		run.stmt(typed.Else)
	case *ast.ForStmt:
		run.stmt(typed.Init)
		if typed.Cond != nil {
			run.cond(typed.Cond)
		}
		run.block(typed.Body.List)
		run.stmt(typed.Post)
	case *ast.RangeStmt:
		run.unit(typed.X)
		run.write(typed.Key, typed.Value)
		run.track.EndStatement()
		run.block(typed.Body.List)
	case *ast.SwitchStmt:
		run.stmt(typed.Init)
		if typed.Tag != nil {
			run.unit(typed.Tag)
		}
		run.clauses(typed.Body.List)
	case *ast.TypeSwitchStmt:
		run.stmt(typed.Init)
		run.stmt(typed.Assign)
		run.clauses(typed.Body.List)
	}
}

func (run *reader) clauses(list []ast.Stmt) {
	for _, stmt := range list {
		run.track.Open()
		switch typed := stmt.(type) {
		case *ast.CaseClause:
			for _, expr := range typed.List {
				run.cond(expr)
			}
			run.block(typed.Body)
		case *ast.CommClause:
			run.stmt(typed.Comm)
			run.block(typed.Body)
		}
		run.track.Close()
	}
}

func (run *reader) cond(expr ast.Expr) {
	binary, isBinary := ast.Unparen(expr).(*ast.BinaryExpr)
	if isBinary && (binary.Op == token.LAND || binary.Op == token.LOR) {
		run.track.Condition(func() {
			run.cond(binary.X)
			run.cond(binary.Y)
		})
		return
	}
	leaf := ast.Unparen(expr)
	if negated, isNot := leaf.(*ast.UnaryExpr); isNot && negated.Op == token.NOT {
		leaf = ast.Unparen(negated.X)
	}
	// A value that is the whole test is a yes or no answer, not a use.
	run.bare, _ = leaf.(*ast.Ident)
	run.unit(expr)
	run.bare = nil
}
