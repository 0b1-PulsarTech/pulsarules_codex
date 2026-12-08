package maploops

import "go/ast"

type scope struct {
	index *Index
	env   map[string]ast.Expr
}

func (sc *scope) resolve(expr ast.Expr) ast.Expr {
	const maxResolveDepth = 8
	for range maxResolveDepth {
		switch typed := expr.(type) {
		case *ast.StarExpr:
			expr = typed.X
		case *ast.ParenExpr:
			expr = typed.X
		case *ast.IndexExpr:
			expr = typed.X
		case *ast.Ident:
			next, known := sc.index.types[typed.Name]
			if !known {
				return expr
			}
			expr = next
		default:
			return expr
		}
	}
	return nil
}

func (sc *scope) isMap(expr ast.Expr) bool {
	_, matched := sc.resolve(expr).(*ast.MapType)
	return matched
}

func (sc *scope) typeOf(expr ast.Expr) ast.Expr {
	switch typed := expr.(type) {
	case *ast.ParenExpr:
		return sc.typeOf(typed.X)
	case *ast.StarExpr:
		return sc.typeOf(typed.X)
	case *ast.UnaryExpr:
		return sc.typeOf(typed.X)
	case *ast.SliceExpr:
		return sc.typeOf(typed.X)
	case *ast.CompositeLit:
		return typed.Type
	case *ast.Ident:
		return sc.named(typed.Name)
	case *ast.SelectorExpr:
		return sc.field(typed)
	case *ast.IndexExpr:
		return sc.element(sc.typeOf(typed.X))
	case *ast.CallExpr:
		return sc.call(typed)
	}
	return nil
}

func (sc *scope) named(name string) ast.Expr {
	if found, ok := sc.env[name]; ok {
		return found
	}
	return sc.index.vars[name]
}

func (sc *scope) element(container ast.Expr) ast.Expr {
	switch typed := sc.resolve(container).(type) {
	case *ast.MapType:
		return typed.Value
	case *ast.ArrayType:
		return typed.Elt
	}
	return nil
}

func (sc *scope) field(sel *ast.SelectorExpr) ast.Expr {
	base := sc.resolve(sc.typeOf(sel.X))
	body, isStruct := base.(*ast.StructType)
	if !isStruct {
		return nil
	}
	for _, member := range body.Fields.List {
		for _, name := range member.Names {
			if name.Name == sel.Sel.Name {
				return member.Type
			}
		}
	}
	return nil
}

func (sc *scope) call(call *ast.CallExpr) ast.Expr {
	results := sc.callResults(call)
	if len(results) == 0 {
		return nil
	}
	return results[0]
}

func (sc *scope) callResults(call *ast.CallExpr) []ast.Expr {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		if fun.Name == "make" || fun.Name == "new" {
			return []ast.Expr{literalType(call)}
		}
		return sc.index.results[fun.Name]
	case *ast.SelectorExpr:
		return sc.methodResults(call, fun)
	}
	return nil
}

func (sc *scope) methodResults(call *ast.CallExpr, fun *ast.SelectorExpr) []ast.Expr {
	pkg, isIdent := fun.X.(*ast.Ident)
	if isIdent && pkg.Name == "maps" && fun.Sel.Name == "Clone" && len(call.Args) == 1 {
		return []ast.Expr{sc.typeOf(call.Args[0])}
	}
	owner := baseName(sc.typeOf(fun.X))
	return sc.index.results[owner+"."+fun.Sel.Name]
}
