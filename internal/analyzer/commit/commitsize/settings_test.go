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
		wantProblems int
		wantExempt   string
	}{
		{name: "defaults", wantMax: 900, wantExempt: "sub/go.sum"},
		{
			name: "overrides", wantMax: 10, wantMixedOK: true, wantExempt: "keep.txt",
			params: pass.ParamSet{
				ParamMaxAdded: 10, ParamAllowMixedGenerated: true,
				ParamExempt: []string{"keep.txt"},
			},
		},
		{
			name: "custom exempt keeps the defaults", wantMax: 900,
			params: pass.ParamSet{ParamExempt: []string{"keep.txt"}}, wantExempt: "go.sum",
		},
		{
			name: "non-positive max falls back", wantMax: 900,
			params: pass.ParamSet{ParamMaxAdded: 0}, wantExempt: "go.sum",
		},
		{
			name: "bad globs are collected", wantMax: 900, wantProblems: 2,
			params: pass.ParamSet{ParamGenerated: []string{"["}, ParamExempt: []string{"["}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := readSettings(testCase.params)
			if got.maxAdded != testCase.wantMax || got.isMixedOK != testCase.wantMixedOK ||
				len(got.problems) != testCase.wantProblems {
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
		"max_added", "generated", "exempt", "allow_mixed_generated", "derived",
	}
	if got := Describe(); got.ID != "commit-size" || !slices.Equal(got.ParamNames(), want) {
		t.Fatalf("Describe() = %+v", got)
	}
}

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 || got.maxAdded != 900 || got.isMixedOK || len(got.derived) != 0 ||
		len(got.generated.Defaults) != 0 || len(got.generated.Project) != 0 ||
		len(got.exempt) != 0 {
		t.Fatalf("settings = %+v, problems = %q", got, problems)
	}
}
