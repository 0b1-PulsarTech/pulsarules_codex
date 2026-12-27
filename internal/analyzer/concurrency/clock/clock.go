package clock

import (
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
	// A controlled clock advances fake time, so its waits are correct code.
	if words.control.runs(file) {
		return nil
	}
	var sites []waitSite
	gauge := measure{ctx: ctx, file: file}
	wrappers := findWrappers(change, gauge, words)
	// Only a test file holds a fake server; a real handler that sleeps is still a defect.
	var simulated latencyLines
	if change.IsTest {
		simulated = latency(file)
	}
	for _, call := range file.Calls {
		sleep, ok := matchSleep(change, words, call)
		if !ok || words.isYield(call) || simulated[call.Line] {
			continue
		}
		millis := sleep.waited(call, gauge)
		message, browser := directMessage(sleep.label, millis), words.isBrowser(file)
		if wrap, found := wrapperAt(wrappers, call.Line); found {
			spent := analyzer.usageOf(ctx, file, wrap)
			// A helper that only a fake server waits on costs the tests nothing.
			if spent.calls == 0 && spent.simulated > 0 {
				continue
			}
			if spent.calls > 0 {
				message, millis = wrapperMessage(wrap, spent), spent.millis
				browser = browser || spent.browser
			}
		}
		advice, hint := words.sleep.advice, words.sleep.hint
		if browser {
			advice, hint = words.browser.advice, words.browser.hint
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

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "concurrency",
		Needs:     needs,
		Summary:   "a time.Sleep outside a synctest file, or a func() time.Time clock field",
		Severity:  "warning",
		ReadsRepo: true,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
