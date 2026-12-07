package forbiddencall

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
		wantCallees  []string
		wantTests    bool
		wantProblems int
	}{
		{"inert by default", nil, nil, true, 0},
		{
			"entries",
			pass.ParamSet{paramCalls: []any{"setTimeout", map[string]any{"callee": "$effect"}}},
			[]string{"setTimeout", "$effect"},
			true, 0,
		},
		{"tests included", pass.ParamSet{paramAllowTests: false}, nil, false, 0},
		{"entry without callee", pass.ParamSet{paramCalls: []any{map[string]any{}}}, nil, true, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			var callees []string
			for _, entry := range got.calls {
				callees = append(callees, entry.Name)
			}
			if !slices.Equal(callees, testCase.wantCallees) ||
				got.isTestAllowed != testCase.wantTests || len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramCalls, paramAllowTests, pass.ParamTestSupport}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Rule != "minimalism" {
		t.Fatalf("rule = %q, want minimalism", desc.Rule)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" || desc.Needs == 0 {
		t.Fatalf("descriptor = %+v", desc)
	}
}
