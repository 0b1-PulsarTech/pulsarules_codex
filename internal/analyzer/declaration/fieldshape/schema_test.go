package fieldshape

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type scalarSettings struct {
	sizes [3]int
	flags [9]bool
}

func (cfg settings) scalars() scalarSettings {
	return scalarSettings{
		sizes: [3]int{cfg.groupSize, cfg.parallelShared, cfg.repeatedShared},
		flags: [9]bool{
			cfg.wireTypes,
			cfg.wholeStructs,
			cfg.skipDependencies,
			cfg.skipSameName,
			cfg.skipGeneric,
			cfg.skipTagged,
			cfg.skipProjections,
			cfg.skipFuncGroups,
			cfg.skipBounds,
		},
	}
}

func defaults() settings {
	return settings{
		groupSize:        3,
		parallelShared:   2,
		repeatedShared:   3,
		wholeStructs:     true,
		skipDependencies: true,
		skipSameName:     true,
		skipGeneric:      true,
		skipTagged:       true,
		skipProjections:  true,
		skipFuncGroups:   true,
		skipBounds:       true,
		ignorePrefixes:   defaultIgnoredPrefixes(),
	}
}

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	belowTwo := defaults()
	belowTwo.groupSize = 1
	wrongType := defaults()
	testCases := []struct {
		name         string
		raw          pass.ParamSet
		want         settings
		wantProblems int
	}{
		{"defaults", nil, defaults(), 0},
		{
			"configured",
			pass.ParamSet{
				paramMinGroup:         4,
				paramMinParallel:      3,
				paramMinRepeated:      5,
				paramWireTypes:        true,
				paramWholeStructs:     false,
				paramSkipDependencies: false,
				paramSkipSameName:     false,
				paramSkipGeneric:      false,
				paramSkipTagged:       false,
				paramSkipProjections:  false,
				paramSkipFuncGroups:   false,
				paramSkipBounds:       false,
				paramIgnorePrefixes:   []string{"old"},
			},
			settings{
				groupSize: 4, parallelShared: 3, repeatedShared: 5, wireTypes: true,
				ignorePrefixes: []string{"old"},
			},
			0,
		},
		{"below two", pass.ParamSet{paramMinGroup: 1}, belowTwo, 1},
		{"wrong type", pass.ParamSet{paramMinRepeated: "wide"}, wrongType, 1},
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
	wantParams := []string{
		paramMinGroup,
		paramMinParallel,
		paramMinRepeated,
		paramIgnorePrefixes,
		paramWireTypes,
		paramWholeStructs,
		paramSkipDependencies,
		paramSkipSameName,
		paramSkipGeneric,
		paramSkipTagged,
		paramSkipProjections,
		paramSkipFuncGroups,
		paramSkipBounds,
		paramClusterFindings,
		pass.ParamTestSupport,
		mirror.ParamSkipConverted,
		mirror.ParamSkipPort,
		mirror.ParamSkipLayer,
		mirror.ParamSkipBoundary,
		mirror.ParamSkipBookkeeping,
		mirror.ParamSkipRoleSuffix,
		mirror.ParamSkipComponentProps,
		mirror.ParamBookkeepingGroups,
		mirror.ParamMirrorSuffixes,
		mirror.ParamBookkeeping,
		mirror.ParamLayerRoles,
		mirror.ParamMinBookkeeping,
	}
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
