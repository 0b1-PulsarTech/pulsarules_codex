package emptywrap

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "empty-wrap"
	needs = syntax.CapCalls | syntax.CapThrows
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
		if fc.Generated || fc.WithTestSupport(support).IsTest {
			return nil
		}
		lines := emptyWrapLines(file)
		findings := make([]finding.Finding, 0, len(lines))
		for _, line := range lines {
			findings = append(findings, analyzer.reporter.At(
				fc.Path, line, messageFor(file.Language), suggestionFor(file.Language),
			))
		}
		return findings
	})
}

func emptyWrapLines(file *syntax.File) []int {
	if file.Language == language.Go {
		return goLines(file.Calls)
	}
	var lines []int
	for _, call := range slices.Concat(file.Calls, file.Constructions) {
		if isEmptyConstructor(call) {
			lines = append(lines, call.Line)
		}
	}
	lines = append(lines, chainedRaiseLines(file, lines)...)
	slices.Sort(lines)
	return slices.Compact(lines)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "errors",
		Summary:  "a wrap with no message: a Go Errorf of only the wrap verb, or an error built from a cause alone",
		Severity: "warning",
		Schema:   pass.TestSupportSchema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Dart,
		},
	}
}
