package resultcount

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID              = "too-many-results"
	paramMaxResults = "max_results"
	needs           = syntax.CapResults
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	limit := cfg.maxResults
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated {
			return nil
		}
		return checkFile(fc, file, analyzer.reporter, limit)
	})
}

func checkFile(
	fc pass.FileChange, file *syntax.File, reporter finding.Reporter, limit int,
) []finding.Finding {
	sites := make([]syntax.Signature, 0, len(file.Functions)+len(file.Signatures))
	for _, fn := range file.Functions {
		sites = append(sites, syntax.Signature{Name: fn.Name, Line: fn.Line, Results: fn.Results})
	}
	sites = append(sites, file.Signatures...)
	slices.SortStableFunc(sites, func(left, right syntax.Signature) int {
		return cmp.Compare(left.Line, right.Line)
	})
	var findings []finding.Finding
	for _, site := range sites {
		if len(site.Results) <= limit {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path,
			site.Line,
			fmt.Sprintf(
				"%s returns %d results, more than the limit of %d",
				site.Name, len(site.Results), limit,
			),
			suggestionFor(file.Language),
		))
	}
	return findings
}

func suggestions() map[language.ID]string {
	const objectType = "return an object type so call sites read by field name"
	return map[language.ID]string{
		language.Python:     "return a NamedTuple or a dataclass so call sites read by field name",
		language.TypeScript: objectType,
		language.JavaScript: objectType,
		language.Svelte:     objectType,
		language.Dart: "return a record with named fields, or a class, " +
			"so call sites read by field name",
	}
}

func suggestionFor(lang language.ID) string {
	if hint, ok := suggestions()[lang]; ok {
		return hint
	}
	return "return a named result of an anonymous struct, or a named struct type " +
		"when it is reused"
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "effective-go",
		Summary:  "a function that returns more than max_results values",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
