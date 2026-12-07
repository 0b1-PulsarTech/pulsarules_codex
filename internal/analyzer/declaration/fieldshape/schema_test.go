package fieldshape

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type scalarSettings struct {
	minGroup, minParallel int
	wireTypes             bool
}

func (cfg settings) scalars() scalarSettings {
	return scalarSettings{cfg.minGroup, cfg.minParallel, cfg.wireTypes}
}

func withSizes(group, parallel int) settings {
	return settings{group, parallel, defaultIgnoredPrefixes(), false}
}

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		want         settings
		wantProblems int
	}{
		{"defaults", nil, withSizes(3, 2), 0},
		{
			"configured", pass.ParamSet{
				paramMinGroup: 4, paramMinParallel: 3, paramWireTypes: true,
				paramIgnorePrefixes: []string{"old"},
			}, settings{4, 3, []string{"old"}, true}, 0,
		},
		{"below two", pass.ParamSet{paramMinGroup: 1}, withSizes(1, 2), 1},
		{"wrong type", pass.ParamSet{paramMinParallel: "wide"}, withSizes(3, 2), 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if !slices.Equal(got.ignorePrefixes, testCase.want.ignorePrefixes) {
				t.Fatalf("ignore prefixes = %q", got.ignorePrefixes)
			}
			if got.scalars() != testCase.want.scalars() || len(problems) != testCase.wantProblems {
				t.Fatalf("settings = %+v, problems = %q", got, problems)
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	wantParams := []string{paramMinGroup, paramMinParallel, paramIgnorePrefixes, paramWireTypes}
	if got := desc.ParamNames(); !slices.Equal(got, wantParams) {
		t.Fatalf("params = %q", got)
	}
	if got := desc.PerPathNames(); !slices.Equal(got, []string{paramMinGroup}) {
		t.Fatalf("per path = %q", got)
	}
	got := [2]string{desc.ID, desc.Severity}
	if got != [2]string{"field-shape", "warning"} {
		t.Fatalf("descriptor = %+v", desc)
	}
}
