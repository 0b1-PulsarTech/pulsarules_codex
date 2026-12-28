package loosedict

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Shapes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		params pass.ParamSet
		want   []string
	}{
		{name: "default"},
		{name: "chosen", params: pass.ParamSet{"shapes": []any{"field", "key"}}},
		{name: "none", params: pass.ParamSet{"shapes": []any{"none"}}},
		{
			name: "unknown", params: pass.ParamSet{"shapes": []any{"fields"}},
			want: []string{`shapes: "fields" is not one of field, type, method, key, none`},
		},
		{
			name: "none with another", params: pass.ParamSet{"shapes": []any{"none", "key"}},
			want: []string{"shapes: none stands alone"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := schema().Check(testCase.params); !slices.Equal(got, testCase.want) {
				t.Fatalf("Check() = %q, want %q", got, testCase.want)
			}
		})
	}
}
