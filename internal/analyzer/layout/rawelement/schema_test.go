package rawelement

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Defaults(t *testing.T) {
	t.Parallel()

	got, problems := schema().Decode(nil)
	if len(problems) != 0 {
		t.Fatalf("problems = %q", problems)
	}
	if got.atomsDir != "src/lib/presentation/atoms" || len(got.elements) != 0 {
		t.Fatalf("settings = %+v", got)
	}
	desc := Describe()
	wantNames := []string{ParamElements, ParamAtomsDir, "shapes"}
	if names := desc.ParamNames(); !slices.Equal(names, wantNames) {
		t.Fatalf("params = %q, want %q", names, wantNames)
	}
	if desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}

func TestDecodeShapes_Errors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		entry       map[string]any
		wantProblem string
	}{
		{
			name:        "missing match",
			entry:       map[string]any{"match": "", "message": "m"},
			wantProblem: "shapes: entry 0: missing match",
		},
		{
			name:  "invalid match",
			entry: map[string]any{"match": "p > span", "message": "m"},
			wantProblem: `shapes: entry 0: match "p > span" is not a tag, ` +
				`.class, [attr=value] or {property: value}`,
		},
		{
			name:        "missing message",
			entry:       map[string]any{"match": "p"},
			wantProblem: "shapes: entry 0: missing message",
		},
		{
			name:        "unknown key",
			entry:       map[string]any{"match": "p", "message": "m", "x": 1},
			wantProblem: `shapes: entry 0: unknown key "x"`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, problems := schema().Decode(pass.ParamSet{
				"shapes": []any{testCase.entry},
			})
			if got := strings.Join(problems, "; "); got != testCase.wantProblem {
				t.Fatalf("problem = %q, want %q", got, testCase.wantProblem)
			}
		})
	}
}
