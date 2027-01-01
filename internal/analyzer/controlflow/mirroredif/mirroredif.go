package mirroredif

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/controlflow/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = mirror.ID
	needs = syntax.CapTwins
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityReminder, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		// Where every else is forbidden, control-flow reports the line and gives the form itself.
		if fc.Generated || controlflow.ForbidsElse(ctx, fc.Path) {
			return nil
		}
		var findings []finding.Finding
		for _, twin := range file.Twins {
			advice, ok := mirror.Advise(file.Language, twin)
			if !ok {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path, twin.ElseLine, advice.Message, advice.Suggestion,
			))
		}
		return findings
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "minimalism",
		Summary:  "an if and its else that run the same statement with one difference",
		Severity: "reminder",
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
