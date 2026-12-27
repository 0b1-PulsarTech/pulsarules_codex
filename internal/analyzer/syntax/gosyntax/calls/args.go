package calls

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
)

func (run *scan) arg(expr ast.Expr) syntax.Arg {
	built := syntax.Arg{Text: types.ExprString(expr), Idents: run.names(expr)}
	if ident, ok := expr.(*ast.Ident); ok {
		built.Ident = ident.Name
		built.Bool = ident.Name == "true" || ident.Name == "false"
	}
	built.Str, built.HasStr = stringLiteral(expr)
	built.Int, built.HasInt = intLiteral(expr)
	built.Interpolated = run.interpolated(expr)
	measure := duration.Go(expr)
	built.Millis, built.Unit, built.HasMillis = measure.Millis, measure.Unit, measure.HasMillis
	if call, ok := expr.(*ast.CallExpr); ok && !isConversion(call) {
		built.Inner = []syntax.Call{run.call(call)}
	}
	return built
}

func (run *scan) names(expr ast.Expr) []string {
	switch typed := expr.(type) {
	case *ast.Ident:
		if _, isImport := run.imports[typed.Name]; !isImport {
			return []string{typed.Name}
		}
	case *ast.SelectorExpr:
		return []string{typed.Sel.Name}
	case *ast.ParenExpr:
		return run.names(typed.X)
	case *ast.StarExpr:
		return run.names(typed.X)
	case *ast.UnaryExpr:
		return run.names(typed.X)
	case *ast.IndexExpr:
		return run.names(typed.X)
	case *ast.SliceExpr:
		return run.names(typed.X)
	case *ast.BinaryExpr:
		return append(run.names(typed.X), run.names(typed.Y)...)
	case *ast.CallExpr:
		return run.conversionNames(typed)
	}
	return nil
}

func (run *scan) conversionNames(call *ast.CallExpr) []string {
	if !isConversion(call) {
		return nil
	}
	var names []string
	for _, arg := range call.Args {
		names = append(names, run.names(arg)...)
	}
	return names
}

func isConversion(call *ast.CallExpr) bool {
	if fun, ok := call.Fun.(*ast.Ident); ok {
		return fun.Name == "string"
	}
	arr, ok := call.Fun.(*ast.ArrayType)
	return ok && arr.Len == nil
}

func stringLiteral(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	raw, err := strconv.Unquote(lit.Value)
	return raw, err == nil
}

func intLiteral(expr ast.Expr) (int, bool) {
	sign := 1
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && (unary.Op == token.SUB || unary.Op == token.ADD) {
		if unary.Op == token.SUB {
			sign = -1
		}
		expr = ast.Unparen(unary.X)
	}
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	const int32Bits = 32
	value, err := strconv.ParseInt(lit.Value, 0, int32Bits)
	if err != nil {
		return 0, false
	}
	return sign * int(value), true
}
