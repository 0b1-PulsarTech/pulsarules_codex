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

const needs = syntax.CapCalls | syntax.CapFields | syntax.CapFunctions | syntax.CapImports

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	var sites []waitSite
	findings := ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		words, ok := vocabulary(file.Language)
		if !ok {
			return nil
		}
		sites = append(sites, analyzer.sleeps(ctx, fc, file, words)...)
		found := analyzer.seams(fc.Path, file, words)
		return append(found, analyzer.timers(ctx, fc, file, words)...)
	})
	return append(findings, rank(analyzer.reporter, sites)...)
}

func matchSleep(change pass.FileChange, words words, call syntax.Call) (callee, bool) {
	idx := slices.IndexFunc(words.sleeps, func(sleep callee) bool {
		return sleep.site == calleeSite{call.Package, words.receiverOf(call), call.Name} &&
			(change.IsTest || !sleep.testOnly)
	})
	if idx < 0 {
		return callee{}, false
	}
	return words.sleeps[idx], true
}

func (analyzer *Analyzer) sleeps(
	ctx *pass.Context, change pass.FileChange, file *syntax.File, words words,
) []waitSite {
	var sites []waitSite
	bubbles := bubbleSpans(file, words)
	gauge := measure{style: words.style, ctx: ctx, file: file}
	wrappers := findWrappers(change, gauge, words)
	for _, call := range file.Calls {
		// A sleep in a synctest bubble advances the fake clock, so flagging it
		// would ask the author to replace correct code.
		sleep, ok := matchSleep(change, words, call)
		if !ok || insideBubble(bubbles, call.Line) || words.isYield(call) {
			continue
		}
		millis := sleep.waited(call, gauge)
		message, browser := directMessage(sleep.label, millis), words.isBrowser(file)
		if wrap, found := wrapperAt(wrappers, call.Line); found {
			spent := analyzer.usageOf(ctx, file, wrap, words)
			if spent.calls > 0 {
				message, millis = wrapperMessage(wrap, spent), spent.millis
				browser = browser || spent.browser
			}
		}
		advice, hint := words.sleepAdvice, words.sleepHint
		if browser {
			advice, hint = words.browserAdvice, words.browserHint
		}
		sites = append(sites, waitSite{
			path: change.Path, line: call.Line, message: message + "; " + advice,
			hint: hint, millis: millis,
		})
	}
	return sites
}

func (sleep callee) waited(call syntax.Call, gauge measure) float64 {
	if sleep.arg >= len(call.Args) {
		return 0
	}
	total, _ := gauge.millis(call.Args[sleep.arg])
	return total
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
