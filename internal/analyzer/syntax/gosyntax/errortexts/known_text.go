package errortexts

import (
	"go/ast"
	"go/token"
	"strconv"
)

func constantsOf(file *ast.File) map[string]string {
	values := map[string]string{}
	conflicts := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		decl, ok := node.(*ast.GenDecl)
		if !ok || decl.Tok != token.CONST {
			return true
		}
		for _, spec := range decl.Specs {
			value, isValue := spec.(*ast.ValueSpec)
			if !isValue {
				continue
			}
			for idx, name := range value.Names {
				if idx >= len(value.Values) {
					continue
				}
				text, isText := stringLiteral(value.Values[idx])
				if !isText {
					continue
				}
				if previous, seen := values[name.Name]; seen && previous != text {
					conflicts[name.Name] = true
					continue
				}
				values[name.Name] = text
			}
		}
		return true
	})
	for name := range conflicts {
		delete(values, name)
	}
	return values
}

func stringLiteral(expr ast.Expr) (string, bool) {
	literal, ok := ast.Unparen(expr).(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(literal.Value)
	if err != nil {
		return "", false
	}
	return text, true
}

func (run *scan) knownText(expr ast.Expr) (string, bool) {
	expr = ast.Unparen(expr)
	if text, ok := stringLiteral(expr); ok {
		return text, true
	}
	if ident, ok := expr.(*ast.Ident); ok {
		text, found := run.constants[ident.Name]
		return text, found
	}
	return "", false
}
