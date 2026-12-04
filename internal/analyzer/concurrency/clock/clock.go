package clock

import (
	"math"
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
		findings := analyzer.sleeps(fc, file, words)
		return append(findings, analyzer.seams(fc.Path, file, words)...)
	})
}

func (analyzer *Analyzer) sleeps(
	change pass.FileChange, file *syntax.File, words words,
) []finding.Finding {
	var findings []finding.Finding
	bubbles := bubbleSpans(file, words)
	for _, call := range file.Calls {
		// A sleep in a synctest bubble advances the fake clock, so flagging it
		// would ask the author to replace correct code.
		idx := slices.IndexFunc(words.sleeps, func(sleep callee) bool {
			return sleep.site == calleeSite{call.Package, words.receiverOf(call), call.Name} &&
				(change.IsTest || !sleep.testOnly)
		})
		if idx < 0 || insideBubble(bubbles, call.Line) || words.isYield(call) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			change.Path,
			call.Line,
			words.sleeps[idx].label+"; "+words.sleepAdvice,
			words.sleepHint,
		))
	}
	return findings
}

func (analyzer *Analyzer) seams(path string, file *syntax.File, words words) []finding.Finding {
	var findings []finding.Finding
	for _, field := range file.Fields {
		if !slices.Contains(words.clockFields, field.Type) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			path,
			field.Line,
			"field "+field.Name+" is a "+words.seamLabel+" clock-injection seam",
			words.seamHint,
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
		// Fake timers are installed for the whole file, not for a lexical span.
		if slices.Contains(words.fakeTimers, call.Name) {
			return []syntax.Span{{Line: 0, EndLine: math.MaxInt}}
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
		ID:    ID,
		Rule:  "concurrency",
		Needs: needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
