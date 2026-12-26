package messageshape

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestSkipsTestAndGenerated(t *testing.T) {
	t.Parallel()

	const source = "ValidationError(\"Invalid session\")\n"
	testCases := []struct {
		name      string
		path      string
		generated bool
		want      int
	}{
		{name: "production", path: "app/a.py", want: 1},
		{name: "test file", path: "tests/test_a.py"},
		{name: "generated file", path: "app/a_generated.py", generated: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: source})
			if testCase.generated {
				for idx := range ctx.ChangedFiles {
					ctx.ChangedFiles[idx].Generated = true
				}
			}
			hits := NewAnalyzer().Analyze(ctx)
			if len(hits) != testCase.want {
				t.Fatalf("findings = %+v, want %d", hits, testCase.want)
			}
		})
	}
}

func TestFindingDetails(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{
		"app/a.py": "ValidationError(\"Invalid session.\")\n",
	})
	checkShape(t, NewAnalyzer().Analyze(ctx), "app/a.py", 1, wantBoth)
}
