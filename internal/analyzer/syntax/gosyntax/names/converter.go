package names

import (
	"go/ast"
	"strings"
)

func isConverter(decl *ast.GenDecl, spec *ast.TypeSpec) bool {
	if hasConverterDirective(spec.Doc) {
		return true
	}
	// Goverter also reads the directive above a type block that declares the converter alone.
	return countInterfaces(decl) == 1 && hasConverterDirective(decl.Doc)
}

func countInterfaces(decl *ast.GenDecl) int {
	total := 0
	for _, spec := range decl.Specs {
		typed, isType := spec.(*ast.TypeSpec)
		if !isType {
			continue
		}
		if _, isInterface := typed.Type.(*ast.InterfaceType); isInterface {
			total++
		}
	}
	return total
}

func hasConverterDirective(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		directive, isLine := strings.CutPrefix(comment.Text, "//")
		if isLine && strings.TrimSpace(directive) == "goverter:converter" {
			return true
		}
	}
	return false
}
