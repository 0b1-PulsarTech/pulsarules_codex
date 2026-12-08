package maploops

import (
	"go/ast"
	"strings"
)

type Index struct {
	types   map[string]ast.Expr
	vars    map[string]ast.Expr
	results map[string][]ast.Expr
}

func NewIndex(files []*ast.File) *Index {
	index := &Index{
		types:   make(map[string]ast.Expr),
		vars:    make(map[string]ast.Expr),
		results: make(map[string][]ast.Expr),
	}
	for _, file := range files {
		for _, decl := range file.Decls {
			switch typed := decl.(type) {
			case *ast.GenDecl:
				index.general(typed)
			case *ast.FuncDecl:
				index.function(typed)
			}
		}
	}
	return index
}

func (index *Index) general(decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		switch typed := spec.(type) {
		case *ast.TypeSpec:
			index.types[typed.Name.Name] = typed.Type
		case *ast.ValueSpec:
			for pos, name := range typed.Names {
				if typed.Type != nil {
					index.vars[name.Name] = typed.Type
				} else if pos < len(typed.Values) {
					index.vars[name.Name] = literalType(typed.Values[pos])
				}
			}
		}
	}
}

func (index *Index) function(decl *ast.FuncDecl) {
	key := decl.Name.Name
	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		key = baseName(decl.Recv.List[0].Type) + "." + key
	}
	index.results[key] = fieldTypes(decl.Type.Results)
}

func fieldTypes(list *ast.FieldList) []ast.Expr {
	if list == nil {
		return nil
	}
	var types []ast.Expr
	for _, field := range list.List {
		for range max(1, len(field.Names)) {
			types = append(types, field.Type)
		}
	}
	return types
}

func baseName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return baseName(typed.X)
	case *ast.ParenExpr:
		return baseName(typed.X)
	case *ast.IndexExpr:
		return baseName(typed.X)
	case *ast.IndexListExpr:
		return baseName(typed.X)
	case *ast.Ident:
		return typed.Name
	}
	return ""
}

func literalType(expr ast.Expr) ast.Expr {
	switch typed := expr.(type) {
	case *ast.CompositeLit:
		return typed.Type
	case *ast.UnaryExpr:
		return literalType(typed.X)
	case *ast.CallExpr:
		if ident, ok := typed.Fun.(*ast.Ident); ok && ident.Name == "make" && len(typed.Args) > 0 {
			return typed.Args[0]
		}
	}
	return nil
}

func isSortName(name string) bool {
	return strings.Contains(strings.ToLower(name), "sort")
}
