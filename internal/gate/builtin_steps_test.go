package gate

import (
	"maps"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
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
			"a full scope keeps every file",
			func(in *Input) { in.Scope = ScopeFull },
			"governance",
			map[string]string{
				"scope": "full", "all_files": "true", "fail_on": "info",
				"require_tools": "true",
			},
		},
		{
			"a changed scope judges since the start of the range",
			func(in *Input) { in.Scope, in.Range = ScopeChanged, "v1..HEAD" },
			"governance",
			map[string]string{
				"scope": "changed", "base": "v1", "fail_on": "info", "require_tools": "true",
				"new_findings": "true",
			},
		},
		{
			"a changed scope takes the target when the range has no start",
			func(in *Input) {
				in.Scope, in.Range, in.Settings.Target = ScopeChanged, "..HEAD", "trunk"
			},
			"governance",
			map[string]string{
				"scope": "changed", "base": "trunk", "fail_on": "info", "require_tools": "true",
				"new_findings": "true",
			},
		},
		{
			"a changed scope takes the target when the range is no span",
			func(in *Input) {
				in.Scope, in.Range, in.Settings.Target = ScopeChanged, "HEAD", "trunk"
			},
			"governance",
			map[string]string{
				"scope": "changed", "base": "trunk", "fail_on": "info", "require_tools": "true",
				"new_findings": "true",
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

func TestBuiltinSteps_ScopeOrigin(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name   string
		scope  Scope
		layers map[gatecfg.Key]gatecfg.Layer
		want   []Origin
	}{
		{
			name:   "a full scope by default names no setting",
			scope:  ScopeFull,
			layers: map[gatecfg.Key]gatecfg.Layer{gatecfg.KeyTarget: gatecfg.LayerProject},
			want:   []Origin{{Layer: gatecfg.LayerProfile}},
		},
		{
			name:   "a changed scope depends on the target",
			scope:  ScopeChanged,
			layers: map[gatecfg.Key]gatecfg.Layer{gatecfg.KeyTarget: gatecfg.LayerProject},
			want: []Origin{
				{Layer: gatecfg.LayerProfile},
				{Layer: gatecfg.LayerProject, Key: gatecfg.KeyTarget},
			},
		},
		{
			name:   "a flagged scope shows the flag",
			scope:  ScopeFull,
			layers: map[gatecfg.Key]gatecfg.Layer{gatecfg.KeyScope: gatecfg.LayerFlag},
			want: []Origin{
				{Layer: gatecfg.LayerProfile},
				{Layer: gatecfg.LayerFlag, Key: gatecfg.KeyScope},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := baseInput()
			input.Scope, input.Layers = testCase.scope, testCase.layers
			got := builtinSteps(input)[0].Origin
			if !slices.Equal(got, testCase.want) {
				t.Errorf("governance origin = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
