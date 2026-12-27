package interpolatedlog

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/logcall"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "interpolated-log"
	needs = syntax.CapCalls | syntax.CapRefs
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		isLog, ok := logcall.Structured(file)
		if !ok || fc.Generated || fc.WithTestSupport(support).IsTest {
			return nil
		}
		var findings []finding.Finding
		for _, call := range file.Calls {
			if !isLog(call) || !hasBuiltMessage(call.Args) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				call.Line,
				"the log message is built from values",
				"keep the message a constant and pass each value as a named field",
			))
		}
		return findings
	})
}

func hasBuiltMessage(args []syntax.Arg) bool {
	for _, arg := range args {
		if arg.Key != "" {
			continue
		}
		if arg.IsText || arg.HasStr || arg.Interpolated {
			return arg.Interpolated
		}
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "logging", Needs: needs,
		Schema:   pass.TestSupportSchema(),
		Summary:  "a logger message built from values instead of a constant text plus fields",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
