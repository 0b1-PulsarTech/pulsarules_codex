package strayoutput

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "stray-output"
	needs = syntax.CapCalls
)

type Analyzer struct {
	reporter finding.Reporter
	callees  map[language.ID][]string
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		callees:  calleeTable(),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if cfg.isExempt(fc, file) {
			return nil
		}
		var findings []finding.Finding
		callees := analyzer.callees[file.Language]
		for _, call := range file.Calls {
			if !isStray(callees, call) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path, call.Line,
				calleeOf(call)+" writes to the process output from library code",
				"log through the injected logger, or write to an injected writer",
			))
		}
		return findings
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "effective-go",
		Summary:  "print, console or debug output left in non-entry library code",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
