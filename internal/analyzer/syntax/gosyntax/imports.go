package gosyntax

import (
	"go/ast"
	"go/token"
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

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
