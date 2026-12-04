package clock

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "time-discipline"

const needs = syntax.CapCalls | syntax.CapFields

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
		words, ok := vocabulary(file.Language)
		if !ok {
			return nil
		}
		findings := analyzer.sleeps(fc.Path, file, words)
		return append(findings, analyzer.seams(fc.Path, file, words)...)
	})
}

func (analyzer *Analyzer) sleeps(path string, file *syntax.File, words words) []finding.Finding {
	var findings []finding.Finding
	bubbles := bubbleSpans(file, words)
	for _, call := range file.Calls {
		// A sleep in a synctest bubble advances the fake clock, so flagging it
		// would ask the author to replace correct code.
		if call.Package != words.sleep.pkg || call.Name != words.sleep.name ||
			insideBubble(bubbles, call.Line) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			path,
			call.Line,
			"time.Sleep call; pace production code on a ticker/context.Done "+
				"and drive test timing with testing/synctest, never a real sleep",
			"replace with a ticker/context wait (production) or synctest.Test (tests)",
		))
	}
	return findings
}

func (analyzer *Analyzer) seams(path string, file *syntax.File, words words) []finding.Finding {
	var findings []finding.Finding
	for _, field := range file.Fields {
		if field.Type != words.clockField {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			path,
			field.Line,
			"field "+field.Name+" is a now func() time.Time clock-injection seam",
			"drive test timing with testing/synctest instead of seaming time "+
				"with a func() time.Time field; richer code takes an injected Clock",
		))
	}
	return findings
}

func bubbleSpans(file *syntax.File, words words) []syntax.Span {
	var bubbles []syntax.Span
	for _, call := range file.Calls {
		if call.Package == words.bubble.pkg && slices.Contains(words.bubble.names, call.Name) {
			bubbles = append(bubbles, syntax.Span{Line: call.Line, EndLine: call.EndLine})
		}
	}
	return bubbles
}

func insideBubble(bubbles []syntax.Span, line int) bool {
	return slices.ContainsFunc(bubbles, func(span syntax.Span) bool {
		return line >= span.Line && line <= span.EndLine
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "concurrency", Needs: needs, Languages: []language.ID{language.Go},
	}
}
