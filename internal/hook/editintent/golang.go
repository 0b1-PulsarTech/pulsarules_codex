package editintent

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"iter"
	"strings"
)

func goDecls(src string) ([]decl, bool) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, false
	}
	var out []decl
	for _, node := range file.Decls {
		switch item := node.(type) {
		case *ast.FuncDecl:
			out = append(out, goFunc(fset, src, item))
		case *ast.GenDecl:
			out = append(out, goGen(item)...)
		}
	}
	return linkPrev(out), true
}

func goFunc(fset *token.FileSet, src string, fn *ast.FuncDecl) decl {
	item := decl{Lang: langGo, Kind: "func", Name: fn.Name.Name, Sig: goSig(fn)}
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		item.Scope = recvBase(fn.Recv.List[0].Type)
	}
	if fn.Body != nil {
		from, to := fset.Position(fn.Body.Pos()).Offset, fset.Position(fn.Body.End()).Offset
		item.Body = strings.Join(strings.Fields(src[from:to]), " ")
	}
	return item
}

func goGen(gen *ast.GenDecl) []decl {
	kind := map[token.Token]string{token.TYPE: "type", token.VAR: "var", token.CONST: "const"}[gen.Tok]
	if kind == "" {
		return nil
	}
	var out []decl
	for _, spec := range gen.Specs {
		for name, body := range specBodies(spec) {
			if name != "_" {
				out = append(out, decl{Lang: langGo, Kind: kind, Name: name, Body: body})
			}
		}
	}
	return out
}

func specBodies(spec ast.Spec) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		switch item := spec.(type) {
		case *ast.TypeSpec:
			yield(item.Name.Name, types.ExprString(item.Type))
		case *ast.ValueSpec:
			typeText := ""
			if item.Type != nil {
				typeText = types.ExprString(item.Type) + " = "
			}
			for idx, name := range item.Names {
				value := ""
				if idx < len(item.Values) {
					value = types.ExprString(item.Values[idx])
				}
				if !yield(name.Name, typeText+value) {
					return
				}
			}
		}
	}
}

func recvBase(expr ast.Expr) string {
	for {
		switch item := expr.(type) {
		case *ast.StarExpr:
			expr = item.X
		case *ast.ParenExpr:
			expr = item.X
		case *ast.IndexExpr:
			expr = item.X
		case *ast.IndexListExpr:
			expr = item.X
		case *ast.Ident:
			return item.Name
		default:
			return "?"
		}
	}
}
