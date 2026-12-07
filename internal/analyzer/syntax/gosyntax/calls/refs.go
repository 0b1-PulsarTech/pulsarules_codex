package calls

import (
	"go/ast"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func producedValues(node ast.Node) []ast.Expr {
	switch typed := node.(type) {
	case *ast.CallExpr:
		return append(methodReceiver(typed), typed.Args...)
	case *ast.ReturnStmt:
		return typed.Results
	case *ast.AssignStmt:
		return typed.Rhs
	case *ast.ValueSpec:
		return typed.Values
	case *ast.KeyValueExpr:
		return []ast.Expr{typed.Value}
	case *ast.CompositeLit:
		return typed.Elts
	case *ast.SendStmt:
		return []ast.Expr{typed.Value}
	}
	return nil
}

func methodReceiver(call *ast.CallExpr) []ast.Expr {
	method, isMethod := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !isMethod {
		return nil
	}
	if _, isValue := ast.Unparen(method.X).(*ast.SelectorExpr); !isValue {
		return nil
	}
	return []ast.Expr{method.X}
}

func (run *scan) ref(expr ast.Expr) {
	line := run.line(expr.Pos())
	switch typed := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		if pkg := run.packageOf(typed.X); pkg != "" {
			run.addRef(line, pkg, typed.Sel.Name)
		}
	case *ast.Ident:
		for _, pkg := range run.dotPaths(typed) {
			run.addRef(line, pkg, typed.Name)
		}
	}
}

func (run *scan) addRef(line int, pkg, name string) {
	run.facts.Refs = append(run.facts.Refs, syntax.Ref{
		Line: line, Package: pkg, Name: name, Produced: true,
	})
}

func (run *scan) fields(structType *ast.StructType) {
	for _, field := range structType.Fields.List {
		fn, ok := field.Type.(*ast.FuncType)
		if !ok || len(field.Names) == 0 || !isNullarySingleResult(fn) {
			continue
		}
		for _, text := range run.resultTypes(fn.Results.List[0].Type) {
			run.facts.Fields = append(run.facts.Fields, syntax.Field{
				Name: field.Names[0].Name, Line: run.line(field.Pos()), Type: "func() " + text,
			})
		}
	}
}

func (run *scan) resultTypes(expr ast.Expr) []string {
	expr = ast.Unparen(expr)
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		if pkg := run.packageOf(sel.X); pkg != "" {
			return []string{pkg + "." + sel.Sel.Name}
		}
	}
	texts := []string{types.ExprString(expr)}
	if ident, ok := expr.(*ast.Ident); ok {
		for _, pkg := range run.dotPaths(ident) {
			texts = append(texts, pkg+"."+ident.Name)
		}
	}
	return texts
}

func isNullarySingleResult(fn *ast.FuncType) bool {
	if fn.Params == nil || len(fn.Params.List) != 0 {
		return false
	}
	return fn.Results != nil && len(fn.Results.List) == 1 && len(fn.Results.List[0].Names) == 0
}
