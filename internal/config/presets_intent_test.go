package config

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
)

func TestStrictFieldShape_ShowsEveryIntent(t *testing.T) {
	t.Parallel()

	testCases := []string{
		mirror.ParamSkipConverted, mirror.ParamSkipPort, mirror.ParamSkipLayer,
		mirror.ParamSkipBookkeeping, mirror.ParamSkipRoleSuffix, mirror.ParamSkipComponentProps,
	}
	for _, testCase := range testCases {
		t.Run(testCase, func(t *testing.T) {
			t.Parallel()

			got, found := PresetParam(PresetStrict, "field-shape", testCase)
			if !found || got != false {
				t.Fatalf("strict %s = (%v, %v), want (false, true)", testCase, got, found)
			}
		})
	}
	if _, found := PresetParam(PresetRecommended, "field-shape", mirror.ParamSkipLayer); found {
		t.Fatal("recommended preset must leave field-shape at its defaults")
	}
}
