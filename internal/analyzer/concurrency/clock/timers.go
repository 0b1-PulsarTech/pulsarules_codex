package clock

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type timerCall struct {
	site        calleeSite
	label       string
	arg         int
	anyReceiver bool
	recurring   bool
}

func (timer timerCall) floor() float64 {
	const (
		recurringFloor = msPerSecond
		oneShotFloor   = 5 * msPerSecond
	)
	// One-shot delays are mostly UI feedback and retry pauses, so only a long one costs a test.
	if timer.recurring {
		return recurringFloor
	}
	return oneShotFloor
}

func timersFor(lang language.ID) []timerCall {
	switch lang {
	case language.Go:
		return []timerCall{
			{
				site:      calleeSite{pkg: "time", name: "NewTicker"},
				label:     "time.NewTicker",
				recurring: true,
			},
			{site: calleeSite{pkg: "time", name: "Tick"}, label: "time.Tick", recurring: true},
			{site: calleeSite{pkg: "time", name: "AfterFunc"}, label: "time.AfterFunc"},
			{site: calleeSite{pkg: "time", name: "NewTimer"}, label: "time.NewTimer"},
		}
	case language.Dart:
		return []timerCall{
			{
				site:      calleeSite{receiver: "Timer", name: "periodic"},
				label:     "Timer.periodic",
				recurring: true,
			},
			{site: calleeSite{name: "Timer"}, label: "Timer"},
		}
	case language.Python:
		return []timerCall{
			{site: calleeSite{pkg: "threading", name: "Timer"}, label: "threading.Timer"},
			{site: calleeSite{name: "call_later"}, label: "call_later", anyReceiver: true},
		}
	case language.TypeScript, language.JavaScript, language.Svelte:
		return []timerCall{
			{
				site:      calleeSite{name: "setInterval"},
				label:     "setInterval",
				arg:       1,
				recurring: true,
			},
			{site: calleeSite{name: "setTimeout"}, label: "setTimeout", arg: 1},
		}
	}
	return nil
}

func (timer timerCall) matches(words words, call syntax.Call) bool {
	if timer.anyReceiver {
		return call.Name == timer.site.name
	}
	return timer.site == calleeSite{call.Package, words.receiverOf(call), call.Name}
}

func isCompositionRoot(file *syntax.File, filePath string) bool {
	if file.Package == "main" {
		return true
	}
	stem := strings.TrimSuffix(path.Base(filePath), path.Ext(filePath))
	if stem == "main" || stem == "__main__" {
		return true
	}
	return slices.ContainsFunc(strings.Split(path.Dir(filePath), "/"), func(dir string) bool {
		return dir == "cmd" || dir == "bin"
	})
}

func (analyzer *Analyzer) timers(
	ctx *pass.Context, change pass.FileChange, file *syntax.File, words words,
) []finding.Finding {
	if change.IsTest || isCompositionRoot(file, change.Path) {
		return nil
	}
	var findings []finding.Finding
	gauge := measure{style: words.style, ctx: ctx, file: file}
	for _, call := range file.Calls {
		idx := slices.IndexFunc(words.timers, func(timer timerCall) bool {
			return timer.matches(words, call)
		})
		if idx < 0 || words.timers[idx].arg >= len(call.Args) {
			continue
		}
		millis, ok := gauge.millis(call.Args[words.timers[idx].arg])
		if !ok || millis < words.timers[idx].floor() {
			continue
		}
		hit := analyzer.reporter.At(change.Path, call.Line, timerMessage(words.timers[idx], millis),
			"take the period or the scheduler as a dependency so a test can drive it")
		hit.Severity = finding.SeverityInfo
		findings = append(findings, hit)
	}
	return findings
}

func timerMessage(timer timerCall, millis float64) string {
	return timer.label + " runs on the real clock with a fixed " + costLabel(millis) +
		" period that no test can control; take the period or scheduler as a dependency"
}
