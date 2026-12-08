package maploops

import (
	"go/ast"
	"go/token"
	"slices"
)

func singleShots(body *ast.BlockStmt) map[ast.Stmt]bool {
	once := make(map[ast.Stmt]bool)
	markList(body.List, true, once)
	return once
}

func markList(list []ast.Stmt, breaks bool, once map[ast.Stmt]bool) {
	exitAfter := false
	for _, stmt := range slices.Backward(list) {
		once[stmt] = exitAfter
		exitAfter = exitAfter || leavesLoop(stmt, breaks)
	}
	for _, stmt := range list {
		markNested(stmt, breaks, once)
	}
}

func markNested(stmt ast.Stmt, breaks bool, once map[ast.Stmt]bool) {
	switch typed := stmt.(type) {
	case *ast.BlockStmt:
		markList(typed.List, breaks, once)
	case *ast.LabeledStmt:
		markNested(typed.Stmt, breaks, once)
	case *ast.IfStmt:
		markList(typed.Body.List, breaks, once)
		if typed.Else != nil {
			markNested(typed.Else, breaks, once)
		}
	case *ast.ForStmt:
		markList(typed.Body.List, false, once)
	case *ast.RangeStmt:
		markList(typed.Body.List, false, once)
	case *ast.SwitchStmt:
		markClauses(typed.Body, once)
	case *ast.TypeSwitchStmt:
		markClauses(typed.Body, once)
	case *ast.SelectStmt:
		markClauses(typed.Body, once)
	}
}

func markClauses(body *ast.BlockStmt, once map[ast.Stmt]bool) {
	for _, clause := range body.List {
		switch typed := clause.(type) {
		case *ast.CaseClause:
			markList(typed.Body, false, once)
		case *ast.CommClause:
			markList(typed.Body, false, once)
		}
	}
}

func leavesLoop(stmt ast.Stmt, breaks bool) bool {
	switch typed := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return typed.Tok == token.GOTO || (breaks && typed.Tok == token.BREAK)
	}
	return false
}
