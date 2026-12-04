package editintent

import (
	"go/ast"
	"go/types"
	"strings"
)

func goSig(fn *ast.FuncDecl) string {
	var out strings.Builder
	if params := fn.Type.TypeParams; params != nil {
		out.WriteString("[" + strings.Join(fieldTypes(params), ", ") + "]")
	}
	out.WriteString("(" + strings.Join(fieldTypes(fn.Type.Params), ", ") + ")")
	results := fieldTypes(fn.Type.Results)
	switch len(results) {
	case 0:
	case 1:
		out.WriteString(" " + results[0])
	default:
		out.WriteString(" (" + strings.Join(results, ", ") + ")")
	}
	return out.String()
}

func fieldTypes(list *ast.FieldList) []string {
	if list == nil {
		return nil
	}
	var out []string
	for _, field := range list.List {
		text := types.ExprString(field.Type)
		for range max(1, len(field.Names)) {
			out = append(out, text)
		}
	}
	return out
}
