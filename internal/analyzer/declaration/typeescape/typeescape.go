package typeescape

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "type-escape"
	needs = syntax.CapTypeEscapes
)

type Analyzer struct {
	reporter finding.Reporter
	rules    map[language.ID]rule
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		rules:    ruleTable(),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest || cfg.isBoundary(fc.Path) {
			return nil
		}
		var findings []finding.Finding
		table := analyzer.rules[file.Language]
		for _, escape := range file.TypeEscapes {
			if message, hint, ok := analyzer.judge(cfg, table, file, escape); ok {
				findings = append(
					findings,
					analyzer.reporter.At(fc.Path, escape.Line, message, hint),
				)
			}
		}
		return findings
	})
}

func (analyzer *Analyzer) judge(
	cfg settings, table rule, file *syntax.File, escape syntax.TypeEscape,
) (message, hint string, isReported bool) {
	if escape.Kind == syntax.EscapeCast {
		if !cfg.runs("cast") || !table.casts || table.isNarrowing(file, escape) {
			return "", "", false
		}
		return "unchecked-cast: a cast to " + escape.Text + " asserts a type the checker cannot see",
			"narrow the " + table.opaque + " value once at the boundary, then keep it typed", true
	}
	if !cfg.runs("untyped") {
		return "", "", false
	}
	return "untyped-annotation: " + escape.Text + " switches the type checker off here",
		"declare a named type, or take " + table.opaque + " and narrow it once at the boundary", true
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "effective-go",
		Summary:  "any, Any or dynamic annotations and unchecked casts outside a boundary",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
