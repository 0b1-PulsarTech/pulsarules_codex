package calls

import (
	"go/ast"
	"path"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func importPaths(file *ast.File) (named map[string]string, dotted []string) {
	named = make(map[string]string, len(file.Imports))
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		switch {
		case spec.Name == nil:
			named[path.Base(got)] = got
		case spec.Name.Name == ".":
			dotted = append(dotted, got)
		case spec.Name.Name != "_":
			named[spec.Name.Name] = got
		}
	}
	return named, dotted
}

func (run *scan) importRefs(file *ast.File) {
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil || (spec.Name != nil && spec.Name.Name == "_") {
			continue
		}
		run.facts.Refs = append(
			run.facts.Refs,
			syntax.Ref{Line: run.line(spec.Pos()), Package: got},
		)
	}
}
