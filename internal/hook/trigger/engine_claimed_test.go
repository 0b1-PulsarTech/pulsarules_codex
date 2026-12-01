package trigger

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestEngine_ClaimedGateSkipsTheFactChecks(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		frequency Frequency
	}{
		{"once per session", OncePerSession},
		{"once per agent", OncePerAgent},
		{"once per turn", OncePerTurn},
		{"once per file", OncePerFile},
		{"once per window", OncePerWindow},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			calls := 0
			row := Row[fakePayload]{
				ID: "a", Event: "E", Mode: "m", Frequency: testCase.frequency,
				Requires: Requires{Language: language.Go},
				Key:      func(in fakePayload) string { return in.file },
				Produce:  text("hello"),
			}
			sink := &fakeSink{}
			engine := Engine[fakePayload]{
				Rows: []Row[fakePayload]{row}, Markers: newFakeMarkers(), Sink: sink,
				Facts: countingFacts{calls: &calls},
			}
			payloads := []fakePayload{{file: "/work/acme/a.go"}}

			_ = engine.Run("m", payloads)
			calls = 0
			_ = engine.Run("m", payloads)

			if calls != 0 {
				t.Errorf("fact calls on the second run = %d, want 0", calls)
			}
			assertStrings(t, "adds", sink.adds, []string{"hello"})
		})
	}
}
