package earlyuses

import (
	"go/ast"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func sameValue(parent ast.Node, child ast.Expr) (ast.Expr, bool) {
	switch typed := parent.(type) {
	case *ast.ParenExpr:
		return typed, true
	case *ast.CallExpr:
		// A conversion is the same value under another type.
		return typed, len(typed.Args) == 1 && typed.Args[0] == child && isType(typed.Fun)
	}
	return nil, false
}

func isType(expr ast.Expr) bool {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType, *ast.InterfaceType:
		return true
	case *ast.Ident:
		if typed.Obj != nil {
			return typed.Obj.Kind == ast.Typ
		}
		return slices.Contains([]string{
			"any", "bool", "byte", "complex64", "complex128", "error", "float32", "float64",
			"int", "int8", "int16", "int32", "int64", "rune", "string",
			"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		}, typed.Name)
	}
	return false
}

func (run *reader) isDeferred(parent ast.Node, depth int) bool {
	call, isCall := parent.(*ast.CallExpr)
	if !isCall || depth == 0 {
		return false
	}
	stmt, isDefer := run.stack[depth-1].(*ast.DeferStmt)
	return isDefer && stmt.Call == call
}

func (run *reader) target(call *ast.CallExpr) (named syntax.Call, isNamed bool) {
	fun := ast.Unparen(call.Fun)
	switch typed := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(typed.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(typed.X)
	}
	named = run.callee(&ast.CallExpr{Fun: fun})
	switch typed := fun.(type) {
	case *ast.Ident:
		// A parameter or a local that holds a function hides the declaration of that name.
		return named, typed.Obj == nil || typed.Obj.Kind == ast.Fun
	case *ast.SelectorExpr:
		// A method on caches[0] has no written path, and without one it reads as a plain function.
		if named.Receiver == "" && named.Via == "" {
			named.Via = named.Name
		}
	}
	return named, true
}
