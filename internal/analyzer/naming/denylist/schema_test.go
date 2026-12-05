package denylist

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
		wantTokens   []string
		wantAllowed  []string
		wantProblems int
	}{
		{"defaults", nil, nil, nil, 0},
		{
			"configured",
			pass.ParamSet{paramTokens: "util, helper", paramAllowedNames: []string{"utilx"}},
			[]string{"util", "helper"},
			[]string{"utilx"},
			0,
		},
		{"wrong type", pass.ParamSet{paramTokens: 3}, nil, nil, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if !slices.Equal(got.tokens, testCase.wantTokens) ||
				!slices.Equal(got.allowed, testCase.wantAllowed) ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{paramTokens, paramAllowedNames}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
