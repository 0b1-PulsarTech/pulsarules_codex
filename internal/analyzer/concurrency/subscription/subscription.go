package subscription

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "observer-subscription"

const needs = syntax.CapCalls | syntax.CapFunctions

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
		terms, ok := vocabulary(file.Language)
		if !ok {
			return nil
		}
		var findings []finding.Finding
		for _, leak := range leaks(file, terms) {
			findings = append(findings, analyzer.report(fc.Path, file.Language, leak))
		}
		return findings
	})
}

func (analyzer *Analyzer) report(
	path string, lang language.ID, leak leakedHandle,
) finding.Finding {
	suggestion := "release it on every path: defer the matching unsubscribe or cancel, " +
		"or tie that release to the ctx with context.AfterFunc"
	if lang != language.Go {
		suggestion = "release it on every path: call the matching unsubscribe or cancel " +
			"in a finally block, a disposer or a teardown hook"
	}
	return analyzer.reporter.At(
		path,
		leak.line,
		fmt.Sprintf(
			"%s from %s is never released in this function; an ephemeral subscription "+
				"ends on its ctx and its handle is released explicitly",
			leak.handle, leak.callee,
		),
		suggestion,
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "eventing", Needs: needs,
		Summary:  "a Subscribe-style method that gives the caller no way to unsubscribe",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
