package typeescapes

import "go/ast"

func markPassThrough(sig *ast.FuncType, body *ast.BlockStmt, dictated map[*ast.Field]bool) {
	if body == nil || sig.Params == nil {
		return
	}
	for _, field := range sig.Params.List {
		if isOpaque(field.Type) && len(field.Names) > 0 && onlyForwarded(body, field.Names) {
			dictated[field] = true
		}
	}
}

func isOpaque(expr ast.Expr) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name == "any"
	case *ast.InterfaceType:
		return typed.Methods == nil || len(typed.Methods.List) == 0
	}
	return false
}

func onlyForwarded(body *ast.BlockStmt, names []*ast.Ident) bool {
	uses := map[string]int{}
	forwarded := map[string]int{}
	ast.Inspect(body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.Ident:
			uses[typed.Name]++
		case *ast.CallExpr:
			for _, arg := range typed.Args {
				if ident, ok := arg.(*ast.Ident); ok {
					forwarded[ident.Name]++
				}
			}
		}
		return true
	})
	for _, name := range names {
		if uses[name.Name] == 0 || uses[name.Name] != forwarded[name.Name] {
			return false
		}
	}
	return true
}
