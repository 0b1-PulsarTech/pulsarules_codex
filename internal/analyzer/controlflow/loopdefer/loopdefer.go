package loopdefer

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "loop-defer"
	needs = syntax.CapCalls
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
		var findings []finding.Finding
		for index := range file.Calls {
			call := &file.Calls[index]
			if !call.DeferredInLoop {
				continue
			}
			findings = append(findings, analyzer.report(fc.Path, call.Line))
		}
		return findings
	})
}

func (analyzer *Analyzer) report(path string, line int) finding.Finding {
	return analyzer.reporter.At(
		path,
		line,
		"defer in a loop body runs when the function returns, not after each pass",
		"move the loop body to its own function so the defer runs once per pass",
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "safety", Needs: needs, Languages: []language.ID{language.Go},
		Summary:  "a defer inside a loop body runs only when the function returns",
		Severity: "warning",
	}
}
