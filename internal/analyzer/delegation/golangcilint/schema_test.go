package golangcilint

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
		wantLinter   string
		wantProblems int
	}{
		{"defaults", nil, "", "auto", 0},
		{
			"configured",
			pass.ParamSet{ParamConfigPath: "/work/acme/lint.yml"},
			"/work/acme/lint.yml", "auto",
			0,
		},
		{"configured linter", pass.ParamSet{ParamLinter: "vxc"}, "", "vxc", 0},
		{"unknown linter", pass.ParamSet{ParamLinter: "other"}, "", "other", 1},
		{"wrong type", pass.ParamSet{ParamConfigPath: 4}, "", "auto", 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got.configPath != testCase.want || got.linter != testCase.wantLinter ||
				len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	if got := desc.ParamNames(); !slices.Equal(got, []string{ParamConfigPath, ParamLinter}) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}
