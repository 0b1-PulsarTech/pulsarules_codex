package sdkimport

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "sdk-outside-adapter"
	needs = syntax.CapImports
)

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityReminder, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		cfg, _ := analyzer.schema.Decode(ctx.ParamsAt(ID, fc.Path))
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest || file.Entry ||
			cfg.isAdapter(fc.Path) || cfg.isAdapter(file.PackagePath) {
			return nil
		}
		for _, spec := range file.Imports {
			got := strings.Trim(spec.Literal, "\"'`")
			if spec.TypeOnly || !isListed(got, file.Language, cfg.modules) ||
				isListed(got, file.Language, cfg.wiring) {
				continue
			}
			// The first import is enough: the whole file has to reach the SDK through the port.
			return []finding.Finding{
				analyzer.reporter.At(
					fc.Path,
					spec.Line,
					fmt.Sprintf("%q is imported outside the adapter that implements the port", got),
					"declare a small port here, move the SDK call to the adapter and inject it at startup",
				),
			}
		}
		return nil
	})
}

func (cfg settings) isAdapter(path string) bool {
	return path != "" && cfg.adapters.Match(strings.ToLower(path))
}

func isListed(path string, lang language.ID, roots []string) bool {
	return slices.ContainsFunc(roots, func(root string) bool {
		return banlist.IsWithin(path, root, lang)
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "instrumentation-port", Needs: needs, Schema: schema(),
		Summary:  "a metrics, tracing or error-reporting SDK imported outside its adapter",
		Severity: "reminder",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
