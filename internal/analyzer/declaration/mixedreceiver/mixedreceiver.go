package mixedreceiver

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "mixed-receivers"
	needs = syntax.CapFunctions | syntax.CapResults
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
	cfg, _ := schema().Decode(ctx.Params(ID))
	findings := analyzer.refused(ctx, cfg.except)
	rules := parseExceptions(cfg.except)
	changed := changedMethods(ctx, cfg)
	if len(changed) == 0 {
		return findings
	}
	addUnchanged(ctx, cfg, changed)
	for _, key := range sortedKeys(changed) {
		site, ok := changed[key].mixedAt(rules)
		if !ok {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			site.file,
			site.fn.Line,
			fmt.Sprintf("type %s mixes pointer and value receivers", key.name),
			"use one receiver kind; a method an interface dictates goes in except",
		))
	}
	return findings
}

func (analyzer *Analyzer) refused(ctx *pass.Context, entries []string) []finding.Finding {
	if len(ctx.ChangedFiles) == 0 {
		return nil
	}
	return slices.Collect(func(yield func(finding.Finding) bool) {
		for _, problem := range invalidExceptions(entries) {
			if !yield(analyzer.reporter.At(
				".pulsarules.yaml", 0, ID+": "+problem, "fix the except param",
			)) {
				return
			}
		}
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "effective-go",
		Summary:   "a type whose methods mix pointer and value receivers",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     needs,
		ReadsRepo: true,
		Languages: []language.ID{language.Go},
	}
}
