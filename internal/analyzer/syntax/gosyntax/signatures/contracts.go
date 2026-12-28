package signatures

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func Contracts(fset *token.FileSet, file *ast.File) []syntax.Signature {
	var found []syntax.Signature
	for _, decl := range file.Decls {
		gen, isGen := decl.(*ast.GenDecl)
		if !isGen || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typed, isType := spec.(*ast.TypeSpec)
			if !isType {
				continue
			}
			if iface, isInterface := typed.Type.(*ast.InterfaceType); isInterface {
				found = append(found, contractsOf(fset, typed.Name.Name, iface)...)
			}
		}
	}
	return found
}

func contractsOf(
	fset *token.FileSet, owner string, iface *ast.InterfaceType,
) []syntax.Signature {
	var found []syntax.Signature
	for _, field := range iface.Methods.List {
		funcType, isMethod := field.Type.(*ast.FuncType)
		if !isMethod || len(field.Names) == 0 {
			continue
		}
		method := signature(fset, field.Names[0].Name, field.Pos(), funcType)
		method.Owner, method.EndLine = owner, fset.Position(field.End()).Line
		found = append(found, method)
	}
	return found
}
