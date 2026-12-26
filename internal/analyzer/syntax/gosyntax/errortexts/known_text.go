package errortexts

import (
	"go/ast"
	"go/token"
	"path"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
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

func (run *scan) knownText(
	expr ast.Expr, stack textalias.Stack[ast.Expr], at int,
) (string, bool) {
	expr = ast.Unparen(expr)
	if text, ok := stringLiteral(expr); ok {
		return text, true
	}
	if ident, ok := expr.(*ast.Ident); ok {
		if stack.Bound(ident.Name, at) {
			return "", false
		}
		text, found := run.constants[ident.Name]
		return text, found
	}
	return "", false
}

func importsOf(file *ast.File) map[string]string {
	named := make(map[string]string, len(file.Imports))
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		switch {
		case spec.Name == nil:
			named[path.Base(got)] = got
		case spec.Name.Name != "_" && spec.Name.Name != ".":
			named[spec.Name.Name] = got
		}
	}
	return named
}
