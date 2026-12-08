package loader

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestMergeSubagentModels(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, base, private string
		want                subagent.Models
	}{
		{"neither sets it", "version: 1\n", "version: 1\n", subagent.Models{}},
		{
			"base only",
			"version: 1\nsubagents:\n  models:\n    claude: {fast: sonnet}\n",
			"version: 1\n",
			subagent.Models{"claude": {"fast": "sonnet"}},
		},
		{
			"upper layer wins per tier",
			"version: 1\nsubagents:\n  models:\n    claude: {fast: sonnet, deep: acme-big}\n",
			"version: 1\nsubagents:\n  models:\n    claude: {fast: acme-small}\n",
			subagent.Models{"claude": {"fast": "acme-small", "deep": "acme-big"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := parseFile(t, ".pulsarules.yaml", testCase.base)
			private := parseFile(t, ".git/pulsarules.yaml", testCase.private)
			got, err := layers{base: base, private: private, rules: testLoader().rules}.merge()
			if err != nil {
				t.Fatalf("merge() error = %v", err)
			}
			if models := got.Subagents.TierModels(); !reflect.DeepEqual(models, testCase.want) {
				t.Fatalf("models = %v, want %v", models, testCase.want)
			}
		})
	}
}
