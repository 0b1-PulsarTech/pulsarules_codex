package gosyntax

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

func headerSummary(source syntax.Source, modulePath, parseError string) *syntax.File {
	summary := &syntax.File{
		ParseError:  parseError,
		Caps:        syntax.CapHeader,
		PackagePath: packagePath(modulePath, source.Path),
	}
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(
		fset, source.Path, source.Content, parser.ParseComments|parser.SkipObjectResolution,
	)
	if tree == nil {
		return summary
	}
	if tree.Name != nil {
		summary.Package = tree.Name.Name
	}
	summary.BuildIgnored = gomod.IsBuildIgnored(tree)
	if brokenImportBlock(fset, tree, err) {
		return summary
	}
	specs, _, _ := importHeader(tree)
	summary.Imports, summary.ImportGroups = imports(fset, &ast.File{Imports: specs}, modulePath)
	return summary
}

func brokenImportBlock(fset *token.FileSet, tree *ast.File, err error) bool {
	var errs scanner.ErrorList
	if !errors.As(err, &errs) {
		return false
	}
	// Like go list: only an error before the end of the import block drops the imports.
	// An error at the end of a file with no body decl is still inside the import block.
	_, end, endOfFile := importHeader(tree)
	limit := fset.PositionFor(end, false).Offset
	return slices.ContainsFunc(errs, func(found *scanner.Error) bool {
		return found.Pos.Offset < limit || (endOfFile && found.Pos.Offset == limit)
	})
}

func importHeader(tree *ast.File) (specs []*ast.ImportSpec, end token.Pos, endOfFile bool) {
	end, endOfFile = tree.FileEnd, true
	for _, decl := range tree.Decls {
		// Like go/build's header reader: an import after another declaration is not one.
		gen, isGen := decl.(*ast.GenDecl)
		if !isGen || gen.Tok != token.IMPORT {
			return specs, decl.Pos(), false
		}
		for _, spec := range gen.Specs {
			if imported, isImport := spec.(*ast.ImportSpec); isImport {
				specs = append(specs, imported)
			}
		}
	}
	return specs, end, endOfFile
}

func imports(fset *token.FileSet, file *ast.File, modulePath string) ([]syntax.Import, []string) {
	if len(file.Imports) == 0 {
		return nil, nil
	}
	found := make([]syntax.Import, 0, len(file.Imports))
	for _, spec := range file.Imports {
		group := 0
		if modulePath != "" {
			group = classify(spec.Path.Value, modulePath)
		}
		found = append(found, syntax.Import{
			Literal: spec.Path.Value,
			Line:    lineOf(fset, spec.Pos()),
			Group:   group,
		})
	}
	if modulePath == "" {
		return found, nil
	}
	return found, []string{"stdlib", "external", modulePath}
}

func packagePath(modulePath, sourcePath string) string {
	dir := path.Dir(sourcePath)
	if dir == "." {
		return modulePath
	}
	return strings.TrimPrefix(path.Join(modulePath, dir), "/")
}

func classify(literal, modulePath string) int {
	const (
		groupStdlib = iota
		groupExternal
		groupModule
	)
	clean := strings.Trim(literal, `"`)
	if clean == modulePath || strings.HasPrefix(clean, modulePath+"/") {
		return groupModule
	}
	if strings.Contains(clean, ".") {
		return groupExternal
	}
	return groupStdlib
}
