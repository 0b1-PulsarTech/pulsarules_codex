package declarations

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestConstants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		source   string
		exported map[string]bool
		want     []syntax.Constant
	}{
		{
			name: "numeric const bindings only",
			source: "export const GRACE_MS = 5500;\nconst SPAN_MS = 60_000;\n" +
				"const scaled = 5 * 1000;\nlet mutable = 3;\nconst NAME = 'x';\n",
			want: []syntax.Constant{
				{Name: "GRACE_MS", Value: "5500", Millis: 5500, HasMillis: true, Exported: true},
				{Name: "SPAN_MS", Value: "60_000", Millis: 60000, HasMillis: true},
			},
		},
		{
			name:     "an export list marks a binding exported",
			source:   "const SETTLE_MS = 250;\n",
			exported: map[string]bool{"SETTLE_MS": true},
			want: []syntax.Constant{
				{Name: "SETTLE_MS", Value: "250", Millis: 250, HasMillis: true, Exported: true},
			},
		},
		{
			name:   "an alias of another const is kept for the reader to follow",
			source: "const A = 2000;\nconst B = A;\nconst C = (B);\n",
			want: []syntax.Constant{
				{Name: "A", Value: "2000", Millis: 2000, HasMillis: true},
				{Name: "B", Value: "A", Alias: "A"},
				{Name: "C", Value: "B", Alias: "B"},
			},
		},
		{name: "ambient declarations are skipped", source: "declare const AMBIENT: 5;\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := tsparse.Parse(testCase.source, core.ScriptKindTS)
			got := Constants(root, testCase.source, testCase.exported)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("constants = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
