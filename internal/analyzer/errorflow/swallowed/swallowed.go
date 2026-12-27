package swallowed

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "swallowed-error"
	needs = syntax.CapSwallows | syntax.CapCalls | syntax.CapComments
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		var findings []finding.Finding
		for _, swallow := range file.Swallows {
			if !isBroad(file.Language, swallow) || isExplained(swallow, file) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				swallow.Line,
				"the handler takes every error and drops it",
				"catch the type you expect, or return, report or raise the error; "+
					"when dropping it is right, say why in a comment inside the handler, "+
					"in two words or more (\"ignore\" and \"do nothing\" say what, not why)",
			))
		}
		return findings
	})
}

func isBroad(lang language.ID, swallow syntax.Swallow) bool {
	switch lang {
	case language.Python, language.Dart:
		return len(swallow.Types) == 0 || slices.ContainsFunc(swallow.Types, isRootType)
	}
	// TypeScript has no typed catch, so a default there may be the narrowest handler possible.
	return swallow.Kind == syntax.SwallowEmpty
}

func isRootType(name string) bool {
	switch name {
	case "Exception", "BaseException", "Object", "dynamic", "Error":
		return true
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "errors", Needs: needs,
		Schema:   schema(),
		Summary:  "a handler that takes every error and drops it with no reason given",
		Severity: "warning",
		Languages: []language.ID{
			language.Python, language.TypeScript, language.JavaScript, language.Svelte,
			language.Dart,
		},
	}
}
