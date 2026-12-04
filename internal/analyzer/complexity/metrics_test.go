package complexity

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCheckFlags(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		flags []syntax.Param
		want  []string
	}{
		{
			name:  "bool parameter is a flag argument",
			flags: []syntax.Param{{Name: "verbose", Line: 4}},
			want:  []string{"4:flag argument \"verbose\" in run"},
		},
		{
			name: "value-like names are exempt",
			flags: []syntax.Param{
				{Name: "fallback", Line: 3},
				{Name: "def", Line: 3},
				{Name: "defaultValue", Line: 3},
				{Name: "dryRun", Line: 5},
			},
			want: []string{"5:flag argument \"dryRun\" in run"},
		},
		{
			name: "named bool reads at the call site and is not flagged",
			flags: []syntax.Param{
				{Name: "force", Line: 3, Named: true},
				{Name: "on", Line: 4},
			},
			want: []string{"4:flag argument \"on\" in run"},
		},
		{name: "no flags"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			reporter := finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)
			fn := syntax.Function{Name: "run", Flags: testCase.flags}
			var got []string
			for _, hit := range checkFlags(pass.FileChange{Path: "a.dart"}, fn, reporter) {
				if hit.RuleID != "flag-arguments" {
					t.Errorf("RuleID = %q, want flag-arguments", hit.RuleID)
				}
				got = append(got, fmt.Sprintf("%d:%s", hit.Line, hit.Message))
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}
