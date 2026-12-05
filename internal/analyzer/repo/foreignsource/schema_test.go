package foreignsource

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		raw           pass.ParamSet
		wantForbidden []string
		wantAllow     bool
		wantProblems  int
	}{
		{"defaults", nil, nil, false, 0},
		{
			"configured",
			pass.ParamSet{ParamForbidden: "python, shell", ParamAllow: []any{"testdata/**"}},
			[]string{"python", "shell"},
			true, 0,
		},
		{"wrong type", pass.ParamSet{ParamForbidden: 4}, nil, false, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if !slices.Equal(got.forbidden, testCase.wantForbidden) ||
				got.allow.Match("testdata/a.py") != testCase.wantAllow ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{ParamForbidden, ParamAllow}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
