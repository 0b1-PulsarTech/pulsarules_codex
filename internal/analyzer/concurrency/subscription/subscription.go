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
			findings = append(findings, analyzer.report(fc.Path, leak))
		}
		return findings
	})
}

func (analyzer *Analyzer) report(path string, leak leakedHandle) finding.Finding {
	return analyzer.reporter.At(
		path,
		leak.line,
		fmt.Sprintf(
			"%s from %s is never released in this function; an ephemeral subscription "+
				"ends on its ctx and its handle is released explicitly",
			leak.handle, leak.callee,
		),
		"release it on every path: defer the matching unsubscribe or cancel, "+
			"or tie that release to the ctx with context.AfterFunc",
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "eventing", Needs: needs, Languages: []language.ID{language.Go},
	}
}
