package gosyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarizeFile_Constants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.Constant
	}{
		{
			name: "a duration const and an exported one",
			body: "package x\nimport \"time\"\nconst pollEvery = 5 * time.Second\n" +
				"const Grace = time.Minute\n",
			want: []syntax.Constant{
				{Name: "pollEvery", Value: "5 * time.Second"},
				{Name: "Grace", Value: "time.Minute", Exported: true},
			},
		},
		{
			name: "a const block keeps only duration entries",
			body: "package x\nimport \"time\"\nconst (\n\tretries = 3\n\tgap = 250 * time.Millisecond\n)\n",
			want: []syntax.Constant{{Name: "gap", Value: "250 * time.Millisecond"}},
		},
		{
			name: "an alias of another const is kept for the reader to follow",
			body: "package x\nimport \"time\"\nconst window = time.Minute\nconst every = window\n",
			want: []syntax.Constant{
				{Name: "window", Value: "time.Minute"},
				{Name: "every", Value: "window"},
			},
		},
		{
			name: "an expression with no unit or two units is skipped",
			body: "package x\nimport \"time\"\nconst a = 5\nconst b = time.Second * time.Second\n" +
				"const c = \"x\"\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeSource(t, testCase.body, plainSource(), "example.com/app")
			if !slices.Equal(got.Constants, testCase.want) {
				t.Fatalf("Constants = %+v, want %+v", got.Constants, testCase.want)
			}
		})
	}
}
