package samesides

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "same-sides"
	needs = syntax.CapSelfPairs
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
		const (
			compareAdvice = "compare with the other value, or use an isNaN check"
			assignAdvice  = "delete it, or write to the field (this.name, self.name)"
		)
		cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		findings := make([]finding.Finding, 0, len(file.SelfPairs))
		for _, pair := range file.SelfPairs {
			if !isMistake(file.Language, pair) {
				continue
			}
			if pair.Op == "=" {
				findings = append(findings, analyzer.reporter.At(
					fc.Path, pair.Line,
					fmt.Sprintf("%s is assigned to itself", pair.Text),
					assignAdvice,
				))
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path, pair.Line,
				fmt.Sprintf("both sides of %s are %s", pair.Op, pair.Text),
				compareAdvice,
			))
		}
		return findings
	})
}

func isMistake(lang language.ID, pair syntax.SelfPair) bool {
	if pair.Op == "=" {
		return pair.Plain && lang != language.Svelte
	}
	return strings.Contains(pair.Text, ".")
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "minimalism",
		Summary:  "a value compared with itself or a variable assigned to itself",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
