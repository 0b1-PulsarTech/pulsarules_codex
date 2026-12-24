package deferredcommits

import (
	"go/ast"
	"go/token"
	"slices"
)

type (
	commitSite struct {
		pos         token.Pos
		passesError bool
	}

	walker struct {
		errName   string
		finishers map[string]bool
		commits   []commitSite
	}
)

func (walk *walker) follow(statements []ast.Stmt, isNilPath bool) {
	for _, statement := range statements {
		switch typed := statement.(type) {
		case *ast.IfStmt:
			var isOpen bool
			if isNilPath, isOpen = walk.branch(typed, isNilPath); !isOpen {
				return
			}
		case *ast.BlockStmt:
			walk.follow(typed.List, isNilPath)
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.ForStmt, *ast.RangeStmt:
			if walk.leavesPath(typed) {
				return
			}
		default:
			if walk.declaresError(typed) {
				return
			}
			walk.scan(typed, isNilPath)
		}
	}
}

func (walk *walker) branch(stmt *ast.IfStmt, isNilPath bool) (isNilAfter, isOpen bool) {
	walk.scan(stmt.Init, isNilPath)
	walk.scan(stmt.Cond, isNilPath)
	operator := walk.errorTest(stmt)
	if operator == token.ILLEGAL {
		// Another condition that returns or rewrites the error may spare the later commit.
		return isNilPath, !walk.leavesPath(stmt)
	}
	nilArm := ast.Stmt(stmt.Body)
	if operator == token.NEQ {
		nilArm = stmt.Else
	}
	if nilArm != nil {
		walk.follow([]ast.Stmt{nilArm}, true)
	}
	if stmt.Else != nil || !endsInReturn(stmt.Body) {
		return isNilPath, true
	}
	return true, operator == token.NEQ
}

func (walk *walker) errorTest(stmt *ast.IfStmt) token.Token {
	if stmt.Init != nil && walk.declaresError(stmt.Init) {
		return token.ILLEGAL
	}
	compared, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok || !walk.isNilCompare(compared) {
		return token.ILLEGAL
	}
	return compared.Op
}

func (walk *walker) isNilCompare(compared *ast.BinaryExpr) bool {
	if compared.Op != token.EQL && compared.Op != token.NEQ {
		return false
	}
	return isIdent(compared.X, walk.errName) && isIdent(compared.Y, "nil") ||
		isIdent(compared.Y, walk.errName) && isIdent(compared.X, "nil")
}

func (walk *walker) leavesPath(stmt ast.Stmt) bool {
	leaves := walk.assignsError(stmt)
	inOwnBody(stmt, func(node ast.Node) {
		if _, ok := node.(*ast.ReturnStmt); ok {
			leaves = true
		}
	})
	return leaves
}

func (walk *walker) assignsError(stmt ast.Stmt) bool {
	found := false
	inOwnBody(stmt, func(node ast.Node) {
		if assign, ok := node.(*ast.AssignStmt); ok {
			found = found || slices.ContainsFunc(assign.Lhs, walk.isError)
		}
	})
	return found
}

func (walk *walker) declaresError(stmt ast.Stmt) bool {
	assign, ok := stmt.(*ast.AssignStmt)
	return ok && assign.Tok == token.DEFINE && slices.ContainsFunc(assign.Lhs, walk.isError)
}

func (walk *walker) isError(expr ast.Expr) bool { return isIdent(expr, walk.errName) }

func endsInReturn(block *ast.BlockStmt) bool {
	if len(block.List) == 0 {
		return false
	}
	_, ok := block.List[len(block.List)-1].(*ast.ReturnStmt)
	return ok
}
