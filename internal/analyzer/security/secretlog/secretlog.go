package secretlog

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/logcall"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "secret-log"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	needs := syntax.CapCalls | syntax.CapRefs
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		isLog, ok := logcall.Any(file)
		if !ok || fc.WithTestSupport(support).IsTest || strings.HasSuffix(fc.Path, "_test.go") ||
			strings.HasSuffix(fc.Path, "_test.dart") {
			return nil
		}
		var findings []finding.Finding
		for _, call := range file.Calls {
			if !isLog(call) {
				continue
			}
			for _, name := range secretArgs(call.Args) {
				findings = append(findings, analyzer.reporter.At(
					fc.Path,
					call.Line,
					fmt.Sprintf(
						"%q looks like a secret and reaches a log or print call; "+
							"logs and script output are stored and shared",
						name,
					),
					"log a redacted form, a length or nothing at all",
				))
			}
		}
		return findings
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "security", Needs: syntax.CapCalls | syntax.CapRefs,
		Schema:   pass.TestSupportSchema(),
		Summary:  "a log or print call whose argument names a secret",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
