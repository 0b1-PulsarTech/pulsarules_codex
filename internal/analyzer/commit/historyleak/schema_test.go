package historyleak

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
			"configured",
			pass.ParamSet{ParamPrivateTerms: []string{"acme-internal"}},
			[]string{"acme-internal"},
		},
		{
			"blank entries are trimmed away",
			pass.ParamSet{ParamPrivateTerms: []any{" a ", ""}},
			[]string{"a"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if len(problems) != 0 || !slices.Equal(got.privateTerms, testCase.want) {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(
		got,
		[]string{ParamPrivateTerms, ParamDetect, ParamDetectExempt, ParamRequireScanned},
	) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
