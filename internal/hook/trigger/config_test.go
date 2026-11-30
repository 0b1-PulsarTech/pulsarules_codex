package trigger

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
)

func TestFromConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		in   hookcfg.Frequency
		want Frequency
	}{
		{"every call", hookcfg.FrequencyEveryCall, EveryCall},
		{"once per session", hookcfg.FrequencyOncePerSession, OncePerSession},
		{"once per agent", hookcfg.FrequencyOncePerAgent, OncePerAgent},
		{"once per turn", hookcfg.FrequencyOncePerTurn, OncePerTurn},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := FromConfig(testCase.in); got != testCase.want {
				t.Errorf("FromConfig(%q) = %v, want %v", testCase.in, got, testCase.want)
			}
		})
	}
}
