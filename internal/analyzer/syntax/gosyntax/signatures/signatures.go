package signatures

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast/testfunc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps = syntax.CapResults | syntax.CapTestFuncs | syntax.CapClosures |
	syntax.CapFirstStatement | syntax.CapRest

func Collect(fset *token.FileSet, file *ast.File, funcs []syntax.Function) []syntax.Signature {
	var found []syntax.Signature
	next := 0
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			if typed.Body == nil {
				found = append(found, signature(fset, typed.Name.Name, typed.Pos(), typed.Type))
				return true
			}
			if next < len(funcs) {
				describe(fset, &funcs[next], file, typed)
			}
			next++
		case *ast.FuncLit:
			literal := signature(fset, closureName, typed.Pos(), typed.Type)
			literal.Anonymous = true
			found = append(found, literal)
		case *ast.TypeSpec:
			if funcType, ok := typed.Type.(*ast.FuncType); ok {
				found = append(found, signature(fset, typed.Name.Name, typed.Pos(), funcType))
			}
		case *ast.InterfaceType:
			found = append(found, interfaceMethods(fset, typed)...)
		}
		return true
	})
	return found
}

func describe(fset *token.FileSet, fn *syntax.Function, file *ast.File, decl *ast.FuncDecl) {
	fn.Results = resultsOf(decl.Type.Results)
	fn.ParamTypes = paramTypesOf(decl.Type.Params)
	fn.FirstStatement = firstStatement(fset, decl.Body)
	fn.Private = !decl.Name.IsExported() || !hasExportedReceiver(decl)
	fn.Rest = restOf(fset, decl.Type, decl.Body)
	fn.Test = testfunc.IsTestCode(file, decl)
	kind, _ := testfunc.Kind(file, decl)
	fn.Example = kind == testfunc.KindExample
}

func hasExportedReceiver(decl *ast.FuncDecl) bool {
	if decl.Recv == nil || len(decl.Recv.List) == 0 {
		return true
	}
	receiver := decl.Recv.List[0].Type
	for {
		switch typed := receiver.(type) {
		case *ast.StarExpr:
			receiver = typed.X
		case *ast.ParenExpr:
			receiver = typed.X
		case *ast.IndexExpr:
			receiver = typed.X
		case *ast.IndexListExpr:
			receiver = typed.X
		case *ast.Ident:
			return typed.IsExported()
		default:
			return true
		}
	}
}

func interfaceMethods(fset *token.FileSet, iface *ast.InterfaceType) []syntax.Signature {
	var found []syntax.Signature
	for _, field := range iface.Methods.List {
		funcType, ok := field.Type.(*ast.FuncType)
		// An embedded interface has no method name of its own to report.
		if !ok || len(field.Names) == 0 {
			continue
		}
		found = append(found, signature(fset, field.Names[0].Name, field.Pos(), funcType))
	}
	return found
}

func signature(
	fset *token.FileSet, name string, pos token.Pos, funcType *ast.FuncType,
) syntax.Signature {
	return syntax.Signature{
		Name:       name,
		Line:       fset.Position(pos).Line,
		Results:    resultsOf(funcType.Results),
		ParamTypes: paramTypesOf(funcType.Params),
	}
}

func paramTypesOf(list *ast.FieldList) []syntax.ParamType {
	if list == nil {
		return nil
	}
	var params []syntax.ParamType
	for _, field := range list.List {
		typeText := types.ExprString(field.Type)
		if len(field.Names) == 0 {
			params = append(params, syntax.ParamType{Type: typeText})
			continue
		}
		for _, name := range field.Names {
			params = append(params, syntax.ParamType{Name: name.Name, Type: typeText})
		}
	}
	return params
}

func resultsOf(list *ast.FieldList) []syntax.Result {
	if list == nil {
		return nil
	}
	var results []syntax.Result
	for _, field := range list.List {
		typeText := types.ExprString(field.Type)
		if len(field.Names) == 0 {
			results = append(results, syntax.Result{Type: typeText})
			continue
		}
		for _, name := range field.Names {
			results = append(results, syntax.Result{Name: name.Name, Type: typeText})
		}
	}
	return results
}
