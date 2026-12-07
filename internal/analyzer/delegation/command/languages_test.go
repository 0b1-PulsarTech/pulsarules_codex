//go:build unix

package command

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestAnalyze_BuiltinRunsOnlyWhereTheProjectHasItsLanguage(t *testing.T) {
	testCases := []struct {
		name  string
		tools []string
		has   language.ID
		want  []finding.Unavailable
	}{
		{name: "no python: silent without the binary", has: language.Go},
		{
			name: "python present: reported without the binary", has: language.Python,
			want: []finding.Unavailable{{Analyzer: "ruff", Reason: "binary not found"}},
		},
		{
			name:  "python present: runs with the binary",
			tools: []string{"ruff"},
			has:   language.Python,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", binDir(t, testCase.tools...))
			ctx := pythonContext(t)
			ctx.HasLanguage = func(id language.ID) bool { return id == testCase.has }
			if got := NewAnalyzer(nil).Analyze(ctx); len(got) != 0 {
				t.Fatalf("findings = %+v, want none", got)
			}
			if got := ctx.NotRun.Items(); !slices.Equal(got, testCase.want) {
				t.Errorf("NotRun = %v, want %v", got, testCase.want)
			}
		})
	}
}
