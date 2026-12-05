package singleletter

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
		wantExported bool
		wantAllowed  []string
		wantProblems int
	}{
		{"defaults", nil, false, nil, 0},
		{
			"configured",
			pass.ParamSet{paramExportedOnly: true, paramAllowedNames: "i,j"},
			true,
			[]string{"i", "j"},
			0,
		},
		{"wrong type", pass.ParamSet{paramExportedOnly: "maybe"}, false, nil, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.exportedOnly != testCase.wantExported ||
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
	want := []string{paramExportedOnly, paramAllowedNames}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
