package filesize

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	wantNames := []string{ParamMaxLines, ParamErrorLines, pass.ParamExtensions}
	if got := desc.ParamNames(); !slices.Equal(got, wantNames) {
		t.Fatalf("params = %q, want %q", got, wantNames)
	}
	wantPerPath := []string{ParamMaxLines, ParamErrorLines}
	if got := desc.PerPathNames(); !slices.Equal(got, wantPerPath) {
		t.Fatalf("per path = %q, want %q", got, wantPerPath)
	}
}

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		wantMax      int
		wantError    int
		wantProblems []string
	}{
		{"defaults", nil, 180, 0, nil},
		{"explicit zero keeps the cap off", pass.ParamSet{"error_lines": 0}, 180, 0, nil},
		{"unrelated param leaves the cap off", pass.ParamSet{"max_lines": 150}, 150, 0, nil},
		{"configured", pass.ParamSet{"max_lines": 100, "error_lines": 150}, 100, 150, nil},
		{
			"error cap not above max",
			pass.ParamSet{"max_lines": 100, "error_lines": 100},
			100, 100,
			[]string{"error_lines: must be above max_lines"},
		},
		{
			"wrong type keeps default",
			pass.ParamSet{"max_lines": "wide"},
			180, 0,
			[]string{"max_lines: want a whole number above 0"},
		},
		{
			"negative cap",
			pass.ParamSet{"error_lines": -3},
			180, 0,
			[]string{"error_lines: want a whole number, 0 or more"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.maxLines != testCase.wantMax || got.errorLines != testCase.wantError {
				t.Fatalf("settings = %+v", got)
			}
			if !slices.Equal(problems, testCase.wantProblems) {
				t.Fatalf("problems = %q, want %q", problems, testCase.wantProblems)
			}
			if !slices.Equal(got.extensions, language.SourceExtensions()) {
				t.Fatalf("extensions = %q", got.extensions)
			}
		})
	}
}
