package complexity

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
		want         thresholds
		wantProblems int
	}{
		{"defaults", nil, thresholds{maxComplexity: 15, maxFuncLines: 80, maxParams: 5}, 0},
		{
			"configured",
			pass.ParamSet{paramMaxComplexity: 20, paramMaxParams: 7},
			thresholds{maxComplexity: 20, maxFuncLines: 80, maxParams: 7},
			0,
		},
		{
			"wrong type",
			pass.ParamSet{paramMaxFuncLines: "wide"},
			thresholds{maxComplexity: 15, maxFuncLines: 80, maxParams: 5},
			1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got != testCase.want || len(problems) != testCase.wantProblems {
				t.Fatalf("thresholds = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestMagicSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		raw            pass.ParamSet
		wantAllowed    []string
		wantAttributes int
		wantProblems   int
	}{
		{"defaults", nil, defaultAllowedNumbers(), len(defaultExemptAttributes()), 0},
		{
			"configured",
			pass.ParamSet{paramAllowedNumbers: "7", paramExemptAttributes: []string{"r"}},
			[]string{"7"},
			1, 0,
		},
		{
			"wrong type",
			pass.ParamSet{paramAllowedNumbers: 7},
			defaultAllowedNumbers(), len(defaultExemptAttributes()), 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := magicSchema().Decode(testCase.raw)
			if !slices.Equal(got.allowed, testCase.wantAllowed) ||
				len(got.attributes) != testCase.wantAttributes ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramMaxComplexity, paramMaxFuncLines, paramMaxParams}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if got := desc.PerPathNames(); !slices.Equal(got, want) {
		t.Fatalf("per path = %q", got)
	}
	magic := DescribeMagicNumber()
	wantMagic := []string{
		paramAllowedNumbers, "extra_languages", paramExemptAttributes, pass.ParamTestSupport,
	}
	if got := magic.ParamNames(); !slices.Equal(got, wantMagic) {
		t.Fatalf("magic params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || magic.Schema == nil || magic.Summary == "" {
		t.Fatalf("descriptors = %+v, %+v", desc, magic)
	}
}
