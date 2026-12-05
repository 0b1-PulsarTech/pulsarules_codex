package clock

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	calleeSite struct{ pkg, receiver, name string }

	callee struct {
		site     calleeSite
		label    string
		testOnly bool
		arg      int
	}

	bubbleCalls struct {
		pkg   string
		names []string
	}

	words struct {
		sleeps      []callee
		timers      []timerCall
		bubble      bubbleCalls
		fakeTimers  []string
		clockFields []string
		seamLabel   string
		sleepAdvice string
		sleepHint   string
		seamHint    string
		style       durationStyle
		// A browser suite waits on the page clock, which fake timers in the runner cannot reach.
		browserImports []string
		browserAdvice  string
		browserHint    string
		// Go also sets Receiver on a package-qualified call, so only Dart reads it.
		byReceiver bool
		// A zero-length wait yields to the event loop and waits on no clock.
		yieldArg string
	}
)

func (vocab words) isYield(call syntax.Call) bool {
	return vocab.yieldArg != "" && len(call.Args) > 0 && call.Args[0].Text == vocab.yieldArg
}

func (vocab words) isBrowser(file *syntax.File) bool {
	return slices.ContainsFunc(file.Imports, func(imp syntax.Import) bool {
		return slices.ContainsFunc(vocab.browserImports, func(lib string) bool {
			return strings.Contains(imp.Literal, lib)
		})
	})
}

func (vocab words) receiverOf(call syntax.Call) string {
	if vocab.byReceiver {
		return call.Receiver
	}
	return ""
}

func vocabulary(lang language.ID) (words, bool) {
	vocab, ok := baseVocabulary(lang)
	vocab.timers = timersFor(lang)
	return vocab, ok
}

func baseVocabulary(lang language.ID) (words, bool) {
	switch lang {
	case language.Go:
		return goWords(), true
	case language.Dart:
		return dartWords(), true
	case language.Python:
		return pythonWords(), true
	case language.TypeScript, language.JavaScript, language.Svelte:
		return scriptWords(), true
	}
	return words{}, false
}

func goWords() words {
	return words{
		sleeps: []callee{
			{site: calleeSite{pkg: "time", name: "Sleep"}, label: "time.Sleep call"},
		},
		style:       styleGo,
		bubble:      bubbleCalls{pkg: "testing/synctest", names: []string{"Test", "Run"}},
		clockFields: []string{"func() time.Time"},
		seamLabel:   "now func() time.Time",
		sleepAdvice: "pace production code on a ticker/context.Done " +
			"and drive test timing with testing/synctest, never a real sleep",
		sleepHint: "replace with a ticker/context wait (production) or synctest.Test (tests)",
		seamHint: "drive test timing with testing/synctest instead of seaming time " +
			"with a func() time.Time field; richer code takes an injected Clock",
	}
}

func dartWords() words {
	return words{
		sleeps: []callee{
			{site: calleeSite{receiver: "Future", name: "delayed"}, label: "Future.delayed call"},
			{site: calleeSite{name: "sleep"}, label: "sleep call"},
		},
		style:       styleDart,
		bubble:      bubbleCalls{names: []string{"fakeAsync"}},
		clockFields: []string{"DateTime Function()"},
		seamLabel:   "DateTime Function()",
		sleepAdvice: "pace production code on a Timer or stream " +
			"and drive test timing with package:fake_async, never a real wait",
		sleepHint: "replace with a Timer wait (production) or fakeAsync with async.elapse (tests)",
		seamHint: "drive test timing with fakeAsync instead of seaming time " +
			"with a DateTime Function() field",
		byReceiver: true,
		yieldArg:   "Duration.zero",
	}
}
