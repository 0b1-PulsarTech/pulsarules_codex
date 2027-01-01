package lockedcalls

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

func exits(stmt ast.Stmt) bool {
	switch typed := stmt.(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	case *ast.ExprStmt:
		call, ok := typed.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		name, ok := call.Fun.(*ast.Ident)
		return ok && name.Name == "panic"
	}
	return false
}

func lockCall(expr ast.Expr) (lock, method string) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return "", ""
	}
	member, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	switch member.Sel.Name {
	case "Lock", "Unlock", "RLock", "RUnlock":
		return types.ExprString(member.X), member.Sel.Name
	}
	return "", ""
}

func without(held []string, lock string) []string {
	idx := slices.Index(held, lock)
	if idx < 0 {
		return held
	}
	return slices.Delete(slices.Clone(held), idx, idx+1)
}

func both(left, right []string) []string {
	return slices.DeleteFunc(slices.Clone(left), func(lock string) bool {
		return !slices.Contains(right, lock)
	})
}

type target struct {
	loop bool
	ways [][]string
}

func (run *scan) pushTarget(isLoop bool) *target {
	held := &target{loop: isLoop}
	run.targets = append(run.targets, held)
	return held
}

func (run *scan) popTarget() {
	run.targets = run.targets[:len(run.targets)-1]
}

func (run *scan) branch(stmt *ast.BranchStmt, held []string) {
	if len(run.targets) == 0 {
		return
	}
	switch stmt.Tok {
	case token.BREAK:
		top := run.targets[len(run.targets)-1]
		top.ways = append(top.ways, slices.Clone(held))
	case token.CONTINUE:
		for idx := range slices.Backward(run.targets) {
			if run.targets[idx].loop {
				run.targets[idx].ways = append(run.targets[idx].ways, slices.Clone(held))
				return
			}
		}
	}
}

func (run *scan) loop(held []string, body *ast.BlockStmt) []string {
	target := run.pushTarget(true)
	run.bodyWays(target, body.List, held)
	run.popTarget()
	target.ways = append(target.ways, held)
	return run.intersect(held, target.ways)
}

func (run *scan) switchClauses(held []string, body *ast.BlockStmt) []string {
	ways, hasDefault := run.clauseWays(held, body)
	if !hasDefault {
		ways = append(ways, held)
	}
	return run.intersect(held, ways)
}

func (run *scan) selectClauses(held []string, body *ast.BlockStmt) []string {
	ways, _ := run.clauseWays(held, body)
	ways = append(ways, held)
	return run.intersect(held, ways)
}

func (run *scan) clauseWays(held []string, body *ast.BlockStmt) ([][]string, bool) {
	target := run.pushTarget(false)
	hasDefault := false
	for _, item := range body.List {
		var list []ast.Stmt
		switch clause := item.(type) {
		case *ast.CaseClause:
			hasDefault = hasDefault || len(clause.List) == 0
			list = clause.Body
		case *ast.CommClause:
			hasDefault = hasDefault || clause.Comm == nil
			list = clause.Body
		}
		run.bodyWays(target, list, held)
	}
	run.popTarget()
	return target.ways, hasDefault
}

func (run *scan) bodyWays(target *target, list []ast.Stmt, held []string) {
	after, leaves := run.block(list, held)
	if !leaves {
		target.ways = append(target.ways, slices.Clone(after))
	}
}

func (run *scan) intersect(held []string, ways [][]string) []string {
	result := slices.Clone(held)
	for _, way := range ways {
		result = both(result, way)
	}
	return result
}
