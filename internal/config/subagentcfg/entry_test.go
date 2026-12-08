package subagentcfg

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestEntryOverlaidTierModels(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		base, private Entry
		want          subagent.Models
	}{
		{"unset", Entry{}, Entry{}, subagent.Models{}},
		{
			"base only",
			Entry{Models: map[string]map[string]string{"claude": {"fast": " sonnet "}}},
			Entry{},
			subagent.Models{"claude": {"fast": "sonnet"}},
		},
		{
			"private wins per tier and base fills the rest",
			Entry{Models: map[string]map[string]string{
				"claude": {"fast": "sonnet", "deep": "acme-big"},
			}},
			Entry{Models: map[string]map[string]string{
				"claude": {"fast": "acme-small"}, "antigravity": {"deep": "acme-pro"},
			}},
			subagent.Models{
				"claude":      {"fast": "acme-small", "deep": "acme-big"},
				"antigravity": {"deep": "acme-pro"},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := testCase.base.Overlaid(testCase.private).TierModels()
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("TierModels() = %v, want %v", got, testCase.want)
			}
		})
	}
}
