package governance

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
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
