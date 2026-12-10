package gate

import (
	"maps"
	"testing"
)

func TestBuiltinSteps_Options(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name   string
		mutate func(*Input)
		id     string
		want   map[string]string
	}{
		{
			"governance carries fail_on and delegated linters",
			func(in *Input) {
				in.Settings.FailOn = "warning"
				in.Delegated = []string{"ruff", "biome-lint"}
			},
			"governance",
			map[string]string{
				"scope": "full", "all_files": "true", "fail_on": "warning",
				"require_tools": "true", "delegated": "biome-lint,ruff",
			},
		},
		{
			"history uses the range", func(in *Input) { in.Range = "main..feat" }, "history",
			map[string]string{"scope": "history", "range": "main..feat", "fail_on": "info"},
		},
		{
			"required leak asks for a scanned count",
			func(*Input) {},
			"leak",
			map[string]string{
				"analyzer":        "history-leak",
				"range":           "main..HEAD",
				"require_scanned": "true",
			},
		},
		{
			"optional leak does not",
			func(in *Input) { in.Settings.Leak = "optional" },
			"leak",
			map[string]string{
				"analyzer":        "history-leak",
				"range":           "main..HEAD",
				"require_scanned": "false",
			},
		},
		{
			"validate on without overlay still plans",
			func(in *Input) { in.Settings.Validate = "on" },
			"validate",
			map[string]string{"overlay": "true"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			testCase.mutate(&input)
			for _, step := range builtinSteps(input) {
				if step.ID == testCase.id && maps.Equal(step.Options, testCase.want) {
					return
				}
			}
			t.Fatalf(
				"no %s step with options %v in %v",
				testCase.id,
				testCase.want,
				builtinSteps(input),
			)
		})
	}
}
