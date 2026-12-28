package loosedict

import (
	"fmt"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "loose-dict"
	needs = syntax.CapFunctions | syntax.CapNames | syntax.CapShapes | syntax.CapResults
)

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityReminder, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest ||
			cfg.boundary.Match(filepath.ToSlash(fc.Path)) {
			return nil
		}
		var findings []finding.Finding
		shape := shapeOf(file.Language)
		shape.anyKey = file.Language == language.Go && cfg.judges(shapeKey)
		for _, fn := range file.Functions {
			loose := shape.firstLoose(fn)
			if loose == "" || !isPublic(file, fn) || isSerializer(fn.Name) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				fn.Line,
				fmt.Sprintf("public %s takes or returns %s", fn.Name, loose),
				"name the fields in a type and pass that; an untyped map stays at the I/O edge",
			))
		}
		for _, item := range shape.sites(file, cfg) {
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				item.line,
				item.text,
				"name the fields in a type; a map that is open on purpose can stay, "+
					"or go behind a boundary_paths file",
			))
		}
		return findings
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "types", Needs: needs,
		Schema:   schema(),
		Summary:  "a public signature, field or named type with a map of untyped values",
		Severity: "reminder",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
