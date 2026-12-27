package governance

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/overrides"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func TestOnlyChanged(t *testing.T) {
	t.Parallel()

	hits := []finding.Finding{
		{AnalyzerID: "a", File: "acme.go", Line: 5},
		{AnalyzerID: "b", File: "acme.go", Line: 40},
		{AnalyzerID: "c", File: "acme.go"},
		{AnalyzerID: "d"},
		{AnalyzerID: "build", File: "acme.go", Line: 40, IsBuildError: true},
	}
	changed := vcs.ChangedLines{"acme.go": {{Start: 4, End: 6}}}
	testCases := []struct {
		name  string
		lines *vcs.ChangedLines
		want  []string
	}{
		{"nil keeps everything", nil, []string{"a", "b", "c", "d", "build"}},
		{"changed lines drop the rest", &changed, []string{"a", "c", "d", "build"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := onlyChanged(hits, testCase.lines)
			if len(got) != len(testCase.want) {
				t.Fatalf("got %+v, want ids %v", got, testCase.want)
			}
			for idx, hit := range got {
				if hit.AnalyzerID != testCase.want[idx] {
					t.Fatalf("got %+v, want ids %v", got, testCase.want)
				}
			}
		})
	}
}

func TestKeepReported_ReminderKeepsBuildErrors(t *testing.T) {
	t.Parallel()

	rules := []pass.Override{{
		Analyzers: map[string]pass.OverrideConfig{
			"golangci-lint": {Severity: "reminder"},
		},
	}}
	testCases := []struct {
		name string
		hit  finding.Finding
	}{
		{
			name: "a build error",
			hit: finding.Finding{
				AnalyzerID: "golangci-lint/typecheck", File: "a.go", Line: 5,
				Severity: finding.SeverityError, IsBuildError: true,
			},
		},
		{
			name: "a linter failure",
			hit: finding.Finding{
				AnalyzerID: "golangci-lint", File: "a.go",
				Severity: finding.SeverityError,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			applied := overrides.Apply(
				[]finding.Finding{testCase.hit}, "golangci-lint", rules,
			)
			got := keepReported(applied, Request{})
			if len(got) != 1 || got[0] != testCase.hit {
				t.Fatalf("keepReported() = %+v, want [%+v]", got, testCase.hit)
			}
		})
	}
}
