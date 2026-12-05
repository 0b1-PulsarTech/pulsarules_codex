package packagevar

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
)

func TestAnalyzeLifetimeMarker(t *testing.T) {
	t.Parallel()

	const noReason = "1 pulsarules:process-lifetime marker has no stated reason"
	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name:   "marker above with a reason",
			path:   "src/a.ts",
			source: "// pulsarules:process-lifetime one single flight per page\nlet inflight = 0;\n",
		},
		{
			name: "trailing marker with a reason", path: "src/a.ts",
			source: "let inflight = 0; // pulsarules:process-lifetime one SDK load per page\n",
		},
		{
			name: "python marker above", path: "app/state.py",
			source: "# pulsarules:process-lifetime one pool per process\npool = {}\n",
		},
		{
			name: "svelte module script marker",
			path: "src/A.svelte",
			source: "<script module lang=\"ts\">\n  // pulsarules:process-lifetime SDK loads once per page\n" +
				"  let loaded = false;\n</script>\n",
		},
		{
			name: "marker without a reason is its own finding", path: "src/a.ts",
			source: "// pulsarules:process-lifetime\nlet inflight = 0;\n",
			want:   []string{noReason},
		},
		{
			name: "marker glued to another word is not a marker", path: "src/a.ts",
			source: "// pulsarules:process-lifetimeX because\nlet inflight = 0;\n",
			want:   []string{"2 top-level var inflight"},
		},
		{
			name:   "marker above code on its own line only",
			path:   "src/a.ts",
			source: "const gap = 1; // pulsarules:process-lifetime not this one\nlet inflight = 0;\n",
			want:   []string{"2 top-level var inflight"},
		},
		{
			name: "marker two lines above does not reach", path: "src/a.ts",
			source: "// pulsarules:process-lifetime too far\n\nlet inflight = 0;\n",
			want:   []string{"3 top-level var inflight"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := scriptfixture.Context(t, map[string]string{testCase.path: testCase.source})
			var got []string
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				got = append(got, fmt.Sprintf("%d %s", hit.Line, hit.Message))
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}
