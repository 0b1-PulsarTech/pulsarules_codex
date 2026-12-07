package typeescapes

import "go/ast"

func dictatedFields(file *ast.File) map[*ast.Field]bool {
	asserted := assertedTypes(file)
	dictated := map[*ast.Field]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			if receiverIn(typed, asserted) {
				markSignature(typed.Type, dictated)
			}
			markForwarded(typed.Type, typed.Body, dictated)
			markPassThrough(typed.Type, typed.Body, dictated)
		case *ast.FuncLit:
			markForwarded(typed.Type, typed.Body, dictated)
			markPassThrough(typed.Type, typed.Body, dictated)
		}
		return true
	})
	return dictated
}

func markSignature(sig *ast.FuncType, dictated map[*ast.Field]bool) {
	for _, list := range []*ast.FieldList{sig.Params, sig.Results} {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			dictated[field] = true
		}
	}
}

func markForwarded(sig *ast.FuncType, body *ast.BlockStmt, dictated map[*ast.Field]bool) {
	if body == nil || sig.Params == nil || len(sig.Params.List) == 0 {
		return
	}
	last := sig.Params.List[len(sig.Params.List)-1]
	_, isVariadic := last.Type.(*ast.Ellipsis)
	if !isVariadic || len(last.Names) != 1 || !forwards(body, last.Names[0].Name) {
		return
	}
	dictated[last] = true
}

func forwards(body *ast.BlockStmt, name string) bool {
	var isForwarded bool
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || !call.Ellipsis.IsValid() || len(call.Args) == 0 {
			return true
		}
		if arg, isIdent := call.Args[len(call.Args)-1].(*ast.Ident); isIdent && arg.Name == name {
			isForwarded = true
		}
		return true
	})
	return isForwarded
}

func assertedTypes(file *ast.File) map[string]bool {
	asserted := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "_" || len(spec.Values) != 1 {
			return true
		}
		if name := assertedName(spec.Values[0]); name != "" {
			asserted[name] = true
		}
		return true
	})
	return asserted
}

func assertedName(value ast.Expr) string {
	switch typed := value.(type) {
	case *ast.CompositeLit:
		return baseName(typed.Type)
	case *ast.CallExpr:
		if paren, ok := typed.Fun.(*ast.ParenExpr); ok {
			return baseName(paren.X)
		}
	}
	return ""
}

func baseName(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func receiverIn(decl *ast.FuncDecl, asserted map[string]bool) bool {
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return false
	}
	return asserted[baseName(decl.Recv.List[0].Type)]
}
