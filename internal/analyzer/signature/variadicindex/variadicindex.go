package variadicindex

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "variadic-index"
	needs = syntax.CapRest | syntax.CapClosures
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated {
			return nil
		}
		return checkFile(fc, file, analyzer.reporter)
	})
}

func checkFile(
	fc pass.FileChange, file *syntax.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	for _, fn := range slices.Concat(file.Functions, file.Closures) {
		for _, line := range fn.Rest.Reads {
			findings = append(findings, reporter.At(
				fc.Path,
				line,
				fmt.Sprintf("variadic parameter %s is read by position", fn.Rest.Name),
				"take a named options struct, or range over the values instead of indexing them",
			))
		}
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "flag-arguments",
		Needs:    needs,
		Summary:  "positional indexing of a variadic parameter",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte,
		},
	}
}
