package clock

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/language"

type (
	callee struct{ pkg, name string }

	bubbleCalls struct {
		pkg   string
		names []string
	}

	words struct {
		sleep      callee
		bubble     bubbleCalls
		clockField string
	}
)

func vocabulary(lang language.ID) (words, bool) {
	if lang == language.Go {
		return words{
			sleep:      callee{pkg: "time", name: "Sleep"},
			bubble:     bubbleCalls{pkg: "testing/synctest", names: []string{"Test", "Run"}},
			clockField: "func() time.Time",
		}, true
	}
	return words{}, false
}
