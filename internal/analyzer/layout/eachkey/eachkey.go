package eachkey

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const ID = "each-without-key"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	svelte := func(fc pass.FileChange) bool { return fc.Extension == ".svelte" }
	return ctx.EachSource(svelte, func(fc pass.FileChange, src []byte) []finding.Finding {
		return analyzer.eachIn(fc.Path, string(src))
	})
}

func (analyzer *Analyzer) eachIn(file, text string) []finding.Finding {
	var findings []finding.Finding
	for _, fragment := range sfc.Fragments(text) {
		if fragment.Kind != sfc.Expression {
			continue
		}
		problem, ok := check(text[fragment.Start:fragment.End])
		if !ok {
			continue
		}
		line := 1 + strings.Count(text[:fragment.Start], "\n")
		findings = append(findings, analyzer.reporter.At(
			file, line, problem,
			"key the each block by a stable id, for example {#each rows as row (row.id)}",
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "svelte5-reactivity",
		Summary:  "a Svelte each block with no key expression",
		Severity: "warning",
	}
}
