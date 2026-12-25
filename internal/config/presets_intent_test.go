package config

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
)

func TestStrictFieldShape_ShowsEveryIntentAndKeepsTheBoundarySkip(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		param     string
		wantFound bool
	}{
		{"converted pairs are shown", mirror.ParamSkipConverted, true},
		{"port pairs are shown", mirror.ParamSkipPort, true},
		{"layer pairs are shown", mirror.ParamSkipLayer, true},
		{"bookkeeping pairs are shown", mirror.ParamSkipBookkeeping, true},
		{"role suffix pairs are shown", mirror.ParamSkipRoleSuffix, true},
		{"component props pairs are shown", mirror.ParamSkipComponentProps, true},
		{"the boundary skip keeps its default", mirror.ParamSkipBoundary, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, found := PresetParam(PresetStrict, "field-shape", testCase.param)
			if found != testCase.wantFound || found && got != false {
				t.Fatalf(
					"strict %s = (%v, %v), want found %v",
					testCase.param, got, found, testCase.wantFound,
				)
			}
		})
	}
	if _, found := PresetParam(PresetRecommended, "field-shape", mirror.ParamSkipLayer); found {
		t.Fatal("recommended preset must leave field-shape at its defaults")
	}
}
