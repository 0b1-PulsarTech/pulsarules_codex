package hook

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
)

func TestJudgedScopes(t *testing.T) {
	t.Parallel()

	whole := findings.Judged{Analyzers: []string{"size"}, Files: []string{"a.go"}}
	broken := whole
	broken.All = []finding.Finding{{IsBuildError: true}}
	testCases := []struct {
		name   string
		report findings.Report
		want   []marker.Scope
	}{
		{
			name: "a whole run", report: findings.Report{Judged: whole},
			want: []marker.Scope{{Root: "/work", File: "a.go", Analyzer: "size"}},
		},
		{
			name:   "a part that was not read",
			report: findings.Report{Judged: whole, Gaps: []string{"x"}},
		},
		{name: "a build error", report: findings.Report{Judged: broken}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := judgedScopes("/work", testCase.report); !slices.Equal(got, testCase.want) {
				t.Errorf("judgedScopes() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
