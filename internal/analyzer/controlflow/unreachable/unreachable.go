package unreachable

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "unreachable-code"
	needs = syntax.CapDeadStatements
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
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated {
			return nil
		}
		findings := make([]finding.Finding, 0, len(file.DeadStatements))
		for _, dead := range file.DeadStatements {
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				dead.Line,
				fmt.Sprintf("statement after %s never runs", dead.Exit.Token),
				"delete it, or move it above the exit",
			))
		}
		return findings
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "minimalism",
		Summary:  "a statement after an exit in the same block never runs",
		Severity: "warning",
		Needs:    needs,
		Languages: []language.ID{
			language.Python, language.TypeScript, language.JavaScript, language.Svelte,
		},
	}
}
