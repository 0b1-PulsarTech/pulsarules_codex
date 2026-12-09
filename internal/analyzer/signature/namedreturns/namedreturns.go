package namedreturns

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "named-returns"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return analyzer.analyzeUnits(ctx)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "named-returns", Needs: syntax.CapResults,
		Summary:  "a function returning more than one unnamed result of the same type",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Dart, language.Python, language.TypeScript,
			language.JavaScript, language.Svelte,
		},
	}
}
