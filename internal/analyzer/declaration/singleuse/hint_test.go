package singleuse

import (
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyze_Hint(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{
			name: "used in a parameter default",
			source: "const limit = 9;\nclass Box {\n  size(count = limit) {\n    return count;\n  }\n}\n" +
				"export { Box };\n",
			want: "a parameter default cannot see a local: make it a static of the class",
		},
		{
			name: "named like a parameter without a default",
			source: "const limit = 9;\nfunction run(limit, other = 1) {\n  return limit + other;\n}\n" +
				"export { run };\n",
			want: "move the declaration inside run",
		},
		{
			name:   "used in the body",
			source: "const limit = 9;\nfunction run() {\n  return limit;\n}\nexport { run };\n",
			want:   "move the declaration inside run",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{"src/a.ts": testCase.source})
			ctx.Sources = source.NewFSProvider(
				fstest.MapFS{
					"src/a.ts": {Data: []byte(testCase.source)},
				},
				".",
				source.NewSkipSet(nil),
			)
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != 1 || got[0].Suggestion != testCase.want {
				t.Fatalf("findings = %+v, want one with hint %q", got, testCase.want)
			}
		})
	}
}
