package commitsize

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestReadSettings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		params       pass.ParamSet
		wantMax      int
		wantMixedOK  bool
		wantCommit   bool
		wantProblems int
		wantExempt   string
	}{
		{name: "defaults", wantMax: 900, wantCommit: true, wantExempt: "sub/go.sum"},
		{
			name: "overrides", wantMax: 10, wantMixedOK: true, wantExempt: "keep.txt",
			params: pass.ParamSet{
				ParamMaxAdded: 10, ParamAllowMixedGenerated: true, ParamGeneratedInGit: false,
				ParamExempt: []string{"keep.txt"},
			},
		},
		{
			name: "custom exempt keeps the defaults", wantMax: 900, wantCommit: true,
			params: pass.ParamSet{ParamExempt: []string{"keep.txt"}}, wantExempt: "go.sum",
		},
		{
			name: "non-positive max falls back", wantMax: 900, wantCommit: true,
			params: pass.ParamSet{ParamMaxAdded: 0}, wantExempt: "go.sum",
		},
		{
			name: "bad globs are collected", wantMax: 900, wantCommit: true, wantProblems: 2,
			params: pass.ParamSet{ParamGenerated: []string{"["}, ParamExempt: []string{"["}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := readSettings(testCase.params)
			if got.maxAdded != testCase.wantMax || got.isMixedOK != testCase.wantMixedOK ||
				got.isCommitted != testCase.wantCommit || len(got.problems) != testCase.wantProblems {
				t.Fatalf("readSettings() = %+v", got)
			}
			if testCase.wantExempt != "" && !got.exempt.Match(testCase.wantExempt) {
				t.Fatalf("exempt does not match %q", testCase.wantExempt)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	want := []string{
		"max_added", "generated", "exempt", "allow_mixed_generated", "generated_in_git",
	}
	if got := Describe(); got.ID != "commit-size" || !slices.Equal(got.Params, want) {
		t.Fatalf("Describe() = %+v", got)
	}
}
