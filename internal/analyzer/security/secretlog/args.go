package secretlog

import (
	"go/ast"
	"go/token"
	"strconv"
)

func secretArgs(file *ast.File, args []ast.Expr, imports map[string]bool) []string {
	names := make([]string, 0, len(args))
	for _, arg := range args {
		names = append(names, secretNames(file, arg, imports)...)
	}
	return names
}

func secretNames(file *ast.File, expr ast.Expr, imports map[string]bool) []string {
	switch typed := expr.(type) {
	case *ast.Ident:
		if !imports[typed.Name] && isSecretName(typed.Name) {
			return []string{typed.Name}
		}
	case *ast.SelectorExpr:
		if isSecretName(typed.Sel.Name) {
			return []string{typed.Sel.Name}
		}
	case *ast.ParenExpr:
		return secretNames(file, typed.X, imports)
	case *ast.StarExpr:
		return secretNames(file, typed.X, imports)
	case *ast.UnaryExpr:
		return secretNames(file, typed.X, imports)
	case *ast.IndexExpr:
		return secretNames(file, typed.X, imports)
	case *ast.SliceExpr:
		return secretNames(file, typed.X, imports)
	case *ast.BinaryExpr:
		return append(secretNames(file, typed.X, imports), secretNames(file, typed.Y, imports)...)
	case *ast.CallExpr:
		return callNames(file, typed, imports)
	}
	return nil
}

func callNames(file *ast.File, call *ast.CallExpr, imports map[string]bool) []string {
	if isConversion(call) {
		return secretArgs(file, call.Args, imports)
	}
	if !isSlogAttr(file, call) {
		return nil
	}
	names := secretArgs(file, call.Args, imports)
	if len(call.Args) > 1 && isPlainCall(call.Args[1]) {
		return names
	}
	return append(names, secretKey(call)...)
}

func isPlainCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	return ok && !isConversion(call)
}

func isConversion(call *ast.CallExpr) bool {
	fun, ok := call.Fun.(*ast.Ident)
	if ok {
		return fun.Name == "string"
	}
	arr, ok := call.Fun.(*ast.ArrayType)
	return ok && arr.Len == nil
}

func secretKey(call *ast.CallExpr) []string {
	if len(call.Args) == 0 {
		return nil
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil
	}
	raw, err := strconv.Unquote(lit.Value)
	if err != nil || !isSecretName(raw) {
		return nil
	}
	return []string{raw}
}
