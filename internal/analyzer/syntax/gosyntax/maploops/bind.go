package maploops

import (
	"go/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (sc *scope) bind(list *ast.FieldList) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		for _, name := range field.Names {
			sc.env[name.Name] = field.Type
		}
	}
}

func namedResults(sig *ast.FuncType) map[string]bool {
	named := make(map[string]bool)
	if sig.Results == nil {
		return named
	}
	for _, field := range sig.Results.List {
		for _, name := range field.Names {
			named[name.Name] = true
		}
	}
	return named
}

func (sc *scope) assign(stmt *ast.AssignStmt) {
	if len(stmt.Rhs) == 1 && len(stmt.Lhs) > 1 {
		sc.tuple(stmt)
		return
	}
	for pos, lhs := range stmt.Lhs {
		ident, isIdent := lhs.(*ast.Ident)
		if !isIdent || pos >= len(stmt.Rhs) {
			continue
		}
		if found := sc.typeOf(stmt.Rhs[pos]); found != nil {
			sc.env[ident.Name] = found
		}
	}
}

func (sc *scope) tuple(stmt *ast.AssignStmt) {
	call, isCall := stmt.Rhs[0].(*ast.CallExpr)
	if !isCall {
		return
	}
	results := sc.callResults(call)
	for pos, lhs := range stmt.Lhs {
		if ident, isIdent := lhs.(*ast.Ident); isIdent && pos < len(results) {
			sc.env[ident.Name] = results[pos]
		}
	}
}

func (sc *scope) declare(stmt *ast.DeclStmt) {
	decl, isGen := stmt.Decl.(*ast.GenDecl)
	if !isGen {
		return
	}
	for _, spec := range decl.Specs {
		value, isValue := spec.(*ast.ValueSpec)
		if !isValue {
			continue
		}
		for pos, name := range value.Names {
			declared := value.Type
			if declared == nil && pos < len(value.Values) {
				declared = sc.typeOf(value.Values[pos])
			}
			if declared != nil {
				sc.env[name.Name] = declared
			}
		}
	}
}

func (sc *scope) bindRange(loop *ast.RangeStmt) {
	source := sc.resolve(sc.typeOf(loop.X))
	var key, value ast.Expr
	switch typed := source.(type) {
	case *ast.MapType:
		key, value = typed.Key, typed.Value
	case *ast.ArrayType:
		value = typed.Elt
	}
	for _, pair := range [][2]ast.Expr{{loop.Key, key}, {loop.Value, value}} {
		if ident, isIdent := pair[0].(*ast.Ident); isIdent && pair[1] != nil {
			sc.env[ident.Name] = pair[1]
		}
	}
}

func (sc *scope) container(expr ast.Expr) (syntax.Container, bool) {
	if call, isCall := expr.(*ast.CallExpr); isCall && sc.iterated(call) {
		return syntax.ContainerMap, true
	}
	if sc.isMap(sc.typeOf(expr)) {
		return syntax.ContainerMap, true
	}
	return "", false
}

func (sc *scope) iterated(call *ast.CallExpr) bool {
	sel, isSel := call.Fun.(*ast.SelectorExpr)
	if !isSel || len(call.Args) == 0 {
		return false
	}
	pkg, isIdent := sel.X.(*ast.Ident)
	if !isIdent || pkg.Name != "maps" {
		return false
	}
	switch sel.Sel.Name {
	case "Keys", "Values", "All":
		return sc.isMap(sc.typeOf(call.Args[0]))
	}
	return false
}
