package branch

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		raw  pass.ParamSet
		want []string
	}{
		{"defaults", nil, nil},
		{
			"list",
			pass.ParamSet{ParamExtraTypes: []string{"spike", "lab"}},
			[]string{"spike", "lab"},
		},
		{"comma text", pass.ParamSet{ParamExtraTypes: "spike, lab"}, []string{"spike", "lab"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if len(problems) != 0 || !slices.Equal(got.extraTypes, testCase.want) {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{ParamExtraTypes}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
