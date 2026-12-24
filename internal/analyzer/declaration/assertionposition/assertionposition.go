package assertionposition

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID           = "assertion-position"
	paramEnabled = "enabled"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	if !cfg.isEnabled {
		return nil
	}
	return ctx.EachGoFile(func(
		fc pass.FileChange, fset *token.FileSet, file *ast.File,
	) []finding.Finding {
		fc = fc.WithTestSupport(cfg.testSupport)
		if fc.IsTest || fc.Generated {
			return nil
		}
		return analyzer.checkFile(fset, fc, file)
	})
}

func (analyzer *Analyzer) checkFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File,
) []finding.Finding {
	var findings []finding.Finding
	sawOther := false
	for _, decl := range file.Decls {
		gen, isGen := decl.(*ast.GenDecl)
		switch {
		case isGen && gen.Tok == token.IMPORT:
		case isGen && isAssertionGroup(gen):
			if sawOther {
				findings = append(findings, analyzer.reporter.At(
					fc.Path,
					fset.Position(gen.Pos()).Line,
					"interface assertion is not the first declaration after the imports",
					"move the var _ assertion group above every other declaration",
				))
			}
		default:
			sawOther = true
		}
	}
	return findings
}

func isAssertionGroup(gen *ast.GenDecl) bool {
	if gen.Tok != token.VAR || len(gen.Specs) == 0 {
		return false
	}
	for _, spec := range gen.Specs {
		value, ok := spec.(*ast.ValueSpec)
		if !ok || value.Type == nil || len(value.Values) == 0 {
			return false
		}
		for _, name := range value.Names {
			if name.Name != "_" {
				return false
			}
		}
	}
	return true
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "go-strict",
		Summary:  "a package-level interface assertion that is not first in its file",
		Severity: "warning",
		Schema:   schema(),
	}
}
