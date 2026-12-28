package lockedcalls

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapLockedCalls

type scan struct {
	fset  *token.FileSet
	found []syntax.LockedCall
	// imports holds the local name of each import.
	imports map[string]bool
	targets []*target
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.LockedCall {
	run := &scan{fset: fset, imports: map[string]bool{}}
	for _, spec := range file.Imports {
		if spec.Name != nil {
			run.imports[spec.Name.Name] = true
			continue
		}
		literal, _ := strconv.Unquote(spec.Path.Value)
		run.imports[path.Base(literal)] = true
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			if typed.Body != nil {
				run.block(typed.Body.List, nil)
			}
		case *ast.FuncLit:
			run.block(typed.Body.List, nil)
		}
		return true
	})
	return run.found
}

func (run *scan) block(list []ast.Stmt, held []string) (after []string, leaves bool) {
	held = slices.Clone(held)
	for _, stmt := range list {
		if branch, ok := stmt.(*ast.BranchStmt); ok {
			run.branch(branch, held)
		}
		held = run.stmt(stmt, held)
		if exits(stmt) {
			return held, true
		}
	}
	return held, false
}

func (run *scan) stmt(stmt ast.Stmt, held []string) []string {
	switch typed := stmt.(type) {
	case *ast.ExprStmt:
		return run.expr(typed, held)
	case *ast.DeferStmt:
		if lock, _ := lockCall(typed.Call); lock == "" {
			run.calls(typed.Call, held)
		}
	case *ast.GoStmt:
		for _, arg := range typed.Call.Args {
			run.calls(arg, held)
		}
	case *ast.BlockStmt:
		after, _ := run.block(typed.List, held)
		return after
	case *ast.LabeledStmt:
		return run.stmt(typed.Stmt, held)
	case *ast.IfStmt:
		return run.branches(typed, held)
	default:
		return run.nested(stmt, held)
	}
	return held
}

func (run *scan) expr(stmt *ast.ExprStmt, held []string) []string {
	lock, method := lockCall(stmt.X)
	switch method {
	case "Lock", "RLock":
		return append(held, lock)
	case "Unlock", "RUnlock":
		return without(held, lock)
	}
	run.calls(stmt, held)
	return held
}

func (run *scan) nested(stmt ast.Stmt, held []string) []string {
	switch typed := stmt.(type) {
	case *ast.ForStmt:
		run.calls(typed.Init, held)
		run.calls(typed.Cond, held)
		return run.loop(held, typed.Body)
	case *ast.RangeStmt:
		run.calls(typed.X, held)
		return run.loop(held, typed.Body)
	case *ast.SwitchStmt:
		run.calls(typed.Init, held)
		run.calls(typed.Tag, held)
		return run.switchClauses(held, typed.Body)
	case *ast.TypeSwitchStmt:
		return run.switchClauses(held, typed.Body)
	case *ast.SelectStmt:
		return run.selectClauses(held, typed.Body)
	default:
		run.calls(stmt, held)
		return held
	}
}

func (run *scan) branches(stmt *ast.IfStmt, held []string) []string {
	run.calls(stmt.Init, held)
	run.calls(stmt.Cond, held)
	merged := held
	after, leaves := run.block(stmt.Body.List, held)
	if !leaves {
		merged = both(merged, after)
	}
	switch other := stmt.Else.(type) {
	case *ast.BlockStmt:
		if after, leaves = run.block(other.List, held); !leaves {
			merged = both(merged, after)
		}
	case *ast.IfStmt:
		merged = both(merged, run.branches(other, held))
	}
	return merged
}

func (run *scan) calls(node ast.Node, held []string) {
	if len(held) == 0 || node == nil {
		return
	}
	ast.Inspect(node, func(child ast.Node) bool {
		if _, isClosure := child.(*ast.FuncLit); isClosure {
			return false
		}
		call, ok := child.(*ast.CallExpr)
		if !ok {
			return true
		}
		if member, isMember := call.Fun.(*ast.SelectorExpr); isMember && !run.isPackage(member.X) {
			run.found = append(run.found, syntax.LockedCall{
				Line:     run.fset.Position(call.Pos()).Line,
				Receiver: types.ExprString(member.X), Method: member.Sel.Name,
				Lock: held[len(held)-1],
			})
		}
		return true
	})
}

func (run *scan) isPackage(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Obj == nil && run.imports[ident.Name]
}
