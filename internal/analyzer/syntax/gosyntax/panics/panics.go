package panics

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func IsCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, isIdent := call.Fun.(*ast.Ident)
	return isIdent && ident.Name == "panic"
}

type scope struct {
	isMust   bool
	reraised map[string]bool
}

func Collect(fset *token.FileSet, file *ast.File) []syntax.Throw {
	var found []syntax.Throw
	for _, decl := range file.Decls {
		held := scopeOf(decl)
		ast.Inspect(decl, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || !IsCall(call) {
				return true
			}
			found = append(found, syntax.Throw{
				Line:       fset.Position(call.Pos()).Line,
				Kind:       syntax.ThrowPanic,
				Type:       "panic",
				Sanctioned: held.sanctions(call),
			})
			return true
		})
	}
	return found
}

func scopeOf(decl ast.Decl) scope {
	held := scope{reraised: map[string]bool{}}
	if fn, ok := decl.(*ast.FuncDecl); ok {
		held.isMust = isMustName(fn.Name.Name)
	}
	ast.Inspect(decl, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.AssignStmt:
			bindRecovered(held.reraised, typed.Lhs, typed.Rhs)
		case *ast.ValueSpec:
			names := make([]ast.Expr, 0, len(typed.Names))
			for _, name := range typed.Names {
				names = append(names, name)
			}
			bindRecovered(held.reraised, names, typed.Values)
		case *ast.FuncType:
			bindAnyParams(held.reraised, typed.Params)
		}
		return true
	})
	return held
}

func (held scope) sanctions(call *ast.CallExpr) bool {
	if held.isMust {
		return true
	}
	if len(call.Args) != 1 {
		return false
	}
	arg := ast.Unparen(call.Args[0])
	if ident, ok := arg.(*ast.Ident); ok {
		return held.reraised[ident.Name]
	}
	return isRecoverCall(arg) || types.ExprString(arg) == "http.ErrAbortHandler"
}

func isMustName(name string) bool {
	rest, found := strings.CutPrefix(name, "Must")
	if !found || rest == "" {
		return found
	}
	return !unicode.IsLower([]rune(rest)[0])
}

func isRecoverCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	ident, isIdent := call.Fun.(*ast.Ident)
	return isIdent && ident.Name == "recover"
}

func bindRecovered(into map[string]bool, names, values []ast.Expr) {
	if len(names) != len(values) {
		return
	}
	for idx, value := range values {
		if name, ok := names[idx].(*ast.Ident); ok && isRecoverCall(ast.Unparen(value)) {
			into[name.Name] = true
		}
	}
}

func bindAnyParams(into map[string]bool, params *ast.FieldList) {
	if params == nil {
		return
	}
	for _, field := range params.List {
		if !isAnyType(field.Type) {
			continue
		}
		for _, name := range field.Names {
			into[name.Name] = true
		}
	}
}

func isAnyType(expr ast.Expr) bool {
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name == "any"
	}
	iface, ok := expr.(*ast.InterfaceType)
	return ok && len(iface.Methods.List) == 0
}
