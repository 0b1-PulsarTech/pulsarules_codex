package effectassign

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const ID = "effect-only-assign"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	svelte := func(fc pass.FileChange) bool { return fc.Extension == ".svelte" }
	return ctx.EachSource(svelte, func(fc pass.FileChange, src []byte) []finding.Finding {
		return analyzer.effectsIn(fc.Path, string(src))
	})
}

func (analyzer *Analyzer) effectsIn(file, text string) []finding.Finding {
	scripts, _ := sfc.Extract(text)
	var findings []finding.Finding
	for _, script := range scripts {
		for _, at := range assignedLines(script.Text) {
			line := 1 + strings.Count(script.Text[:at], "\n")
			findings = append(findings, analyzer.reporter.At(
				file, line, "$effect only assigns state, so it derives a value",
				"compute the value with $derived instead of assigning it in an effect",
			))
		}
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "svelte5-reactivity",
		Summary:  "a Svelte $effect whose body only assigns plain state",
		Severity: "warning",
	}
}

func assignedLines(script string) []int {
	lines, _ := assignOnly(script)
	return lines
}
