package singleuse

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "single-use-declaration"

type Analyzer struct {
	providers []declarationSource
	reporter  finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		providers: []declarationSource{goProvider{}, factProvider{}},
		reporter:  finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	var findings []finding.Finding
	for _, provider := range analyzer.providers {
		for _, decl := range provider.Declarations(ctx) {
			if !eligible(decl) {
				continue
			}
			findings = append(
				findings,
				checkCandidate(ctx, provider, decl, analyzer.reporter)...)
		}
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "minimalism", Needs: needs,
		Summary:  "a declaration referenced only inside one function",
		Severity: "warning",
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
	}
}
