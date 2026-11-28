package filerole

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func packageConstraints(ctx *pass.Context, dir string, current *ast.File) map[string]bool {
	files := []*ast.File{current}
	fset := token.NewFileSet()
	ctx.Sources.Walk(func(file string, ext string) bool {
		file = filepath.ToSlash(file)
		if ext != ".go" || path.Dir(file) != dir || ctx.TestClassifier.IsTest(file) {
			return true
		}
		if src, ok := ctx.Sources.Read(file); ok {
			if parsed, err := parser.ParseFile(
				fset,
				file,
				src,
				parser.SkipObjectResolution,
			); err == nil {
				files = append(files, parsed)
			}
		}
		return true
	})
	return constraintFixpoint(files)
}

func constraintFixpoint(files []*ast.File) map[string]bool {
	interfaces := make([]*ast.TypeSpec, 0, len(files))
	for _, file := range files {
		interfaces = append(interfaces, interfaceSpecs(file)...)
	}
	known := make(map[string]bool)
	for changed := true; changed; {
		changed = false
		for _, spec := range interfaces {
			iface, isIface := spec.Type.(*ast.InterfaceType)
			if isIface && !known[spec.Name.Name] && isConstraint(iface, known) {
				known[spec.Name.Name] = true
				changed = true
			}
		}
	}
	return known
}

func interfaceSpecs(file *ast.File) []*ast.TypeSpec {
	var specs []*ast.TypeSpec
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typed, isType := spec.(*ast.TypeSpec)
			if !isType {
				continue
			}
			if _, isIface := typed.Type.(*ast.InterfaceType); isIface {
				specs = append(specs, typed)
			}
		}
	}
	return specs
}

func isConstraint(iface *ast.InterfaceType, known map[string]bool) bool {
	for _, field := range iface.Methods.List {
		if len(field.Names) == 0 && isTypeElement(field.Type, known) {
			return true
		}
	}
	return false
}

func isTypeElement(expr ast.Expr, known map[string]bool) bool {
	switch typed := expr.(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr, *ast.ArrayType, *ast.MapType, *ast.ChanType,
		*ast.FuncType, *ast.StructType:
		return true
	case *ast.Ident:
		if typed.Name == "comparable" || known[typed.Name] {
			return true
		}
		builtin, isType := types.Universe.Lookup(typed.Name).(*types.TypeName)
		return isType && !types.IsInterface(builtin.Type())
	case *ast.SelectorExpr:
		return slices.Contains(
			[]string{"Ordered", "Integer", "Signed", "Unsigned", "Float", "Complex"},
			typed.Sel.Name,
		)
	}
	return false
}
