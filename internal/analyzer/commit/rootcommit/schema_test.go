package rootcommit

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		want         string
		wantProblems []string
	}{
		{"defaults", nil, "", nil},
		{
			"configured",
			pass.ParamSet{ParamRootSubject: ":ghost: Initial Commit"},
			":ghost: Initial Commit",
			nil,
		},
		{
			"wrong type",
			pass.ParamSet{ParamRootSubject: true},
			"",
			[]string{"root_subject: want a string"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.rootSubject != testCase.want || !slices.Equal(problems, testCase.wantProblems) {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{ParamRootSubject}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
