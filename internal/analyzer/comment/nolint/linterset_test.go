package nolint

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

func configFrom(t *testing.T, content string) golangciConfig {
	t.Helper()

	var cfg golangciConfig
	if err := safeyaml.Unmarshal([]byte(content), &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestGolangciConfig_linterSet(t *testing.T) {
	t.Parallel()

	const custom = "  settings:\n    custom:\n      mine: {}\n"
	testCases := []struct {
		name, content, linter string
		wantEnabled           bool
	}{
		{"standard is the default", "version: \"2\"\n", "errcheck", true},
		{"disable beats enable", "linters:\n  enable: [lll]\n  disable: [lll]\n", "lll", false},
		{"custom runs under standard", "linters:\n  default: standard\n" + custom, "mine", true},
		{"custom runs with no default", "linters:\n" + custom, "mine", true},
		{"custom runs under all", "linters:\n  default: all\n" + custom, "mine", true},
		{"custom needs enable under none", "linters:\n  default: none\n" + custom, "mine", false},
		{
			"disabled custom",
			"linters:\n  disable: [mine]\n" + custom, "mine", false,
		},
		{
			"v1 custom runs by default",
			"linters-settings:\n  custom:\n    mine: {}\n", "mine", true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			set := configFrom(t, testCase.content).linterSet(".golangci.yml")
			if got := set.enabled[testCase.linter]; got != testCase.wantEnabled {
				t.Errorf("enabled[%s] = %v, want %v", testCase.linter, got, testCase.wantEnabled)
			}
		})
	}
}
