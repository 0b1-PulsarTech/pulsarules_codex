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
		want         settings
		wantProblems int
	}{
		{name: "defaults", want: settings{linter: RunnerAuto}},
		{
			name: "configured",
			raw:  pass.ParamSet{ParamConfigPath: "/work/acme/lint.yml"},
			want: settings{configPath: "/work/acme/lint.yml", linter: RunnerAuto},
		},
		{
			name: "configured linter",
			raw:  pass.ParamSet{ParamLinter: "vxc"},
			want: settings{linter: RunnerVXC},
		},
		{
			name: "golangci",
			raw:  pass.ParamSet{ParamLinter: "golangci"},
			want: settings{linter: RunnerGolangci},
		},
		{
			name:         "the tool name is not a runner value",
			raw:          pass.ParamSet{ParamLinter: "golangci-lint"},
			want:         settings{linter: "golangci-lint"},
			wantProblems: 1,
		},
		{
			name:         "unknown linter",
			raw:          pass.ParamSet{ParamLinter: "other"},
			want:         settings{linter: "other"},
			wantProblems: 1,
		},
		{
			name:         "wrong type",
			raw:          pass.ParamSet{ParamConfigPath: 4},
			want:         settings{linter: RunnerAuto},
			wantProblems: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if got != testCase.want || len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q, want %+v", got, problems, testCase.want)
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
