package overridereason

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func defaultsOf(id string) (finding.Severity, bool) {
	if id == "unknown" {
		return finding.SeverityInfo, false
	}
	return finding.SeverityError, true
}

func off() *bool {
	disabled := false
	return &disabled
}

func on() *bool {
	enabled := true
	return &enabled
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files []string
		rule  pass.OverrideConfig
		want  int
	}{
		{"disabled without reason", []string{"gen/**"}, pass.OverrideConfig{Enabled: off()}, 1},
		{
			"disabled with reason",
			[]string{"gen/**"},
			pass.OverrideConfig{Enabled: off(), Reason: "generated"},
			0,
		},
		{"blank reason", []string{"gen/**"}, pass.OverrideConfig{Enabled: off(), Reason: "  "}, 1},
		{"severity lowered", []string{"gen/**"}, pass.OverrideConfig{Severity: "warning"}, 1},
		{"severity kept", []string{"gen/**"}, pass.OverrideConfig{Severity: "error"}, 0},
		{
			"severity on an unknown analyzer",
			[]string{"gen/**"},
			pass.OverrideConfig{Severity: "info"},
			0,
		},
		{"enabled again", []string{"gen/**"}, pass.OverrideConfig{Enabled: on()}, 0},
		{"open override is not a path exclusion", nil, pass.OverrideConfig{Enabled: off()}, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			id := "magic-number"
			if testCase.name == "severity on an unknown analyzer" {
				id = "unknown"
			}
			ctx := &pass.Context{Config: &pass.AnalysisConfig{
				Overrides: []pass.Override{
					pass.NewOverride(
						testCase.files,
						map[string]pass.OverrideConfig{id: testCase.rule},
					),
				},
			}}
			got := NewAnalyzer(defaultsOf).Analyze(ctx)
			if len(got) != testCase.want {
				t.Fatalf("got %v, want %d findings", got, testCase.want)
			}
			if len(got) == 1 && got[0].File != ".pulsarules.yaml" {
				t.Errorf("file = %q, want .pulsarules.yaml", got[0].File)
			}
		})
	}
}

func TestAnalyzer_Analyze_noConfig(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer(defaultsOf).Analyze(&pass.Context{}); len(got) != 0 {
		t.Errorf("got %v with no config, want none", got)
	}
}
