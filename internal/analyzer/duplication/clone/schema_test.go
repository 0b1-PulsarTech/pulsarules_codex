package clone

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
		wantPackages int
		wantStmts    int
		wantProblems []string
	}{
		{"defaults", nil, 2, 0, nil},
		{"off", pass.ParamSet{paramMinPackages: 0}, 0, 0, nil},
		{"configured", pass.ParamSet{paramMinPackages: 2, paramMinStatement: 9}, 2, 9, nil},
		{
			"one package",
			pass.ParamSet{paramMinPackages: 1},
			1, 0,
			[]string{"min_packages: must be 0 or at least 2"},
		},
		{
			"one test package",
			pass.ParamSet{"min_test_packages": 1},
			2, 0,
			[]string{"min_test_packages: must be 0 or at least 2"},
		},
		{
			"negative statements",
			pass.ParamSet{paramMinStatement: -1},
			2, 0,
			[]string{"min_statements: want a whole number, 0 or more"},
		},
		{"zero statements is allowed", pass.ParamSet{paramMinStatement: 0}, 2, 0, nil},
		{
			"negative words",
			pass.ParamSet{"min_words": -1},
			2, 0,
			[]string{"min_words: want a whole number, 0 or more"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.minPackages != testCase.wantPackages ||
				got.minStatements != testCase.wantStmts ||
				!slices.Equal(problems, testCase.wantProblems) ||
				len(got.allowed) != 0 {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestSchema_DefaultsAndKinds(t *testing.T) {
	t.Parallel()

	type row struct {
		name, def string
		kind      pass.ParamKind
	}
	testCases := []row{
		{"min_packages", "2", pass.KindCount},
		{"min_test_packages", "3", pass.KindCount},
		{"min_statements", "0", pass.KindCount},
		{"min_words", "8", pass.KindCount},
		{"allow", "", pass.KindStrings},
	}
	specs := schema().Specs()
	got := make([]row, 0, len(specs))
	for _, spec := range specs {
		got = append(got, row{spec.Name, spec.Default, spec.Kind})
	}
	if !slices.Equal(got, testCases) {
		t.Fatalf("specs = %+v, want %+v", got, testCases)
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{
		"min_packages", "min_test_packages", "min_statements", "min_words", "allow",
	}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity != "warning" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
