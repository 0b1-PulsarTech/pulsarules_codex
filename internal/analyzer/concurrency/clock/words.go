package clock

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type (
	calleeSite struct{ pkg, receiver, name string }

	wording struct{ advice, hint string }

	callee struct {
		site     calleeSite
		label    string
		testOnly bool
		arg      int
	}

	words struct {
		sleeps      []callee
		timers      []timerCall
		control     controlSignals
		clockFields []string
		seamLabel   string
		sleep       wording
		seamHint    string
		// A browser suite waits on the page clock, which fake timers in the runner cannot reach.
		browserImports []string
		browser        wording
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
	switch {
	case lang == language.Go:
		return goWords(), true
	case lang == language.Dart:
		return dartWords(), true
	case lang == language.Python:
		return pythonWords(), true
	case lang.IsScriptFamily():
		return scriptWords(), true
	}
	return words{}, false
}

func goWords() words {
	return words{
		sleeps: []callee{
			{site: calleeSite{pkg: "time", name: "Sleep"}, label: "time.Sleep call"},
		},
		timers:      goTimers(),
		control:     controlSignals{imports: []string{"testing/synctest"}},
		clockFields: []string{"func() time.Time"},
		seamLabel:   "now func() time.Time",
		sleep: wording{
			advice: "pace production code on a ticker/context.Done " +
				"and drive test timing with testing/synctest, never a real sleep",
			hint: "replace with a ticker/context wait (production) or synctest.Test (tests)",
		},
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
		timers: dartTimers(),
		control: controlSignals{calls: []controlCall{
			{name: "fakeAsync"}, {name: "FakeAsync"}, {name: "withClock"},
		}},
		clockFields: []string{"DateTime Function()"},
		seamLabel:   "DateTime Function()",
		sleep: wording{
			advice: "pace production code on a Timer or stream " +
				"and drive test timing with package:fake_async, never a real wait",
			hint: "replace with a Timer wait (production) or fakeAsync with async.elapse (tests)",
		},
		seamHint: "drive test timing with fakeAsync instead of seaming time " +
			"with a DateTime Function() field",
		byReceiver: true,
		yieldArg:   "Duration.zero",
	}
}
