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

func TestLinterSet_verdict(t *testing.T) {
	t.Parallel()

	const newer = "linter217"
	testCases := []struct {
		name, content, linter string
		want                  nameVerdict
	}{
		{"enabled", "version: \"2\"\n", "errcheck", verdictRuns},
		{"known but off", "version: \"2\"\n", "funlen", verdictOff},
		{"newer linter under none", "linters:\n  default: none\n", newer, verdictUnlisted},
		{"newer linter under standard", "version: \"2\"\n", newer, verdictUnlisted},
		{"newer linter under all", "linters:\n  default: all\n", newer, verdictRuns},
		{"newer linter under fast", "linters:\n  default: fast\n", newer, verdictRuns},
		{"newer linter under v1 enable-all", "linters:\n  enable-all: true\n", newer, verdictRuns},
		{
			"disabled newer linter under all",
			"linters:\n  default: all\n  disable: [linter217]\n", newer, verdictOff,
		},
		{
			"custom under none is off, not unlisted",
			"linters:\n  default: none\n  settings:\n    custom:\n      mine: {}\n",
			"mine", verdictOff,
		},
		{
			"v1 custom under disable-all is off, not unlisted",
			"linters:\n  disable-all: true\nlinters-settings:\n  custom:\n    mine: {}\n",
			"mine", verdictOff,
		},
		{
			"custom under fast may run",
			"linters:\n  default: fast\n  settings:\n    custom:\n      mine: {}\n",
			"mine", verdictRuns,
		},
		{"v1 preset hides what runs", "linters:\n  presets: [bugs]\n", "funlen", verdictRuns},
		{"v1 preset keeps unlisted", "linters:\n  presets: [bugs]\n", newer, verdictUnlisted},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			set := configFrom(t, testCase.content).linterSet(".golangci.yml")
			if got := set.verdict(testCase.linter); got != testCase.want {
				t.Errorf("verdict(%q) = %q, want %q", testCase.linter, got, testCase.want)
			}
		})
	}
}
