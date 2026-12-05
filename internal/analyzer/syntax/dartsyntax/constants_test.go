package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeConstants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []syntax.Constant
	}{
		{
			name: "duration and numeric consts",
			source: "const _grace = Duration(seconds: 4);\n" +
				"const Span = const Duration(minutes: 1, seconds: 30);\n" +
				"const _retries = 3;\n",
			want: []syntax.Constant{
				{Name: "_grace", Value: "Duration(seconds: 4)", Millis: 4000, HasMillis: true},
				{
					Name: "Span", Value: "const Duration(minutes: 1, seconds: 30)",
					Millis: 90000, HasMillis: true, Exported: true,
				},
				{Name: "_retries", Value: "3"},
			},
		},
		{
			name:   "an alias of another const is kept for the reader to follow",
			source: "const _a = Duration(seconds: 4);\nconst _b = _a;\n",
			want: []syntax.Constant{
				{Name: "_a", Value: "Duration(seconds: 4)", Millis: 4000, HasMillis: true},
				{Name: "_b", Value: "_a", Alias: "_a"},
			},
		},
		{
			name:   "final, non-literal and composite consts are skipped",
			source: "final a = Duration(seconds: 1);\nconst b = [1];\nconst c = 'x';\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file := summarizeInline(t, map[string]string{"lib/a.dart": testCase.source})["lib/a.dart"]
			if !slices.Equal(file.Constants, testCase.want) {
				t.Fatalf("Constants = %+v, want %+v", file.Constants, testCase.want)
			}
		})
	}
}
