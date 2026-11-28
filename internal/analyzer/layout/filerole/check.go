package filerole

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type fileCheck struct {
	fset   *token.FileSet
	fc     pass.FileChange
	active map[string]bool
	known  map[string]bool
}

func (analyzer *Analyzer) checkFile(check fileCheck, file *ast.File) []finding.Finding {
	fc, active := check.fc, check.active
	home := strings.TrimSuffix(path.Base(fc.Path), ".go")
	var findings []finding.Finding
	report := func(pos token.Pos, message, hint string) {
		findings = append(findings, analyzer.reporter.At(
			fc.Path, check.fset.Position(pos).Line, message, hint,
		))
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			switch typed := spec.(type) {
			case *ast.TypeSpec:
				check.checkType(typed, home, report)
			case *ast.ValueSpec:
				if gen.Tok == token.VAR && active[roleErrors] && home != roleErrors {
					checkSentinel(file, typed, report)
				}
			}
		}
	}
	return findings
}

func (check fileCheck) checkType(
	spec *ast.TypeSpec, home string, report func(token.Pos, string, string),
) {
	active := check.active
	switch typ := spec.Type.(type) {
	case *ast.InterfaceType:
		if active[rolePorts] && home != rolePorts && !isConstraint(typ, check.known) &&
			!spec.Assign.IsValid() {
			report(
				spec.Pos(),
				fmt.Sprintf("interface %s is declared outside ports.go", spec.Name.Name),
				"move the interface to ports.go",
			)
		}
	case *ast.StructType:
		if active[roleModels] && home != roleModels && hasModelSuffix(spec.Name.Name) {
			report(
				spec.Pos(),
				fmt.Sprintf("struct %s is declared outside models.go", spec.Name.Name),
				"move the request, response or DTO struct to models.go",
			)
		}
	}
}

func checkSentinel(file *ast.File, spec *ast.ValueSpec, report func(token.Pos, string, string)) {
	for idx, name := range spec.Names {
		if !strings.HasPrefix(name.Name, "Err") || idx >= len(spec.Values) {
			continue
		}
		call, ok := spec.Values[idx].(*ast.CallExpr)
		if ok && goast.PkgCall(file, call, "errors", "New") {
			report(name.Pos(), fmt.Sprintf("sentinel %s is declared outside errors.go", name.Name),
				"move the sentinel error to errors.go")
		}
	}
}

func hasModelSuffix(name string) bool {
	return strings.HasSuffix(name, "Request") || strings.HasSuffix(name, "Response") ||
		strings.HasSuffix(name, "DTO")
}
