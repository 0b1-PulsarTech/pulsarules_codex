package unreachable

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeSvelte(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []finding.Finding
	}{
		{
			name: "return in script",
			source: "<script>\n" +
				"  function run() {\n" +
				"    return 1;\n" +
				"    log();\n" +
				"  }\n" +
				"</script>\n",
			want: []finding.Finding{deadFinding("src/A.svelte", 4, "return")},
		},
		{
			name: "throw in second script",
			source: "<p>hi</p>\n" +
				"<script lang=\"ts\">\n" +
				"  function run() {\n" +
				"    throw failure;\n" +
				"    log(failure);\n" +
				"  }\n" +
				"</script>\n",
			want: []finding.Finding{deadFinding("src/A.svelte", 5, "throw")},
		},
		{
			name:   "markup is ignored",
			source: "<p>hi</p>\n{#if on}\n  <p>{on}</p>\n{/if}\n",
		},
		{
			name: "two scripts report both blocks",
			source: "<script context=\"module\">\n" +
				"  function load() {\n" +
				"    return 1;\n" +
				"    log();\n" +
				"  }\n" +
				"</script>\n" +
				"<script>\n" +
				"  function click() {\n" +
				"    return 2;\n" +
				"    log();\n" +
				"  }\n" +
				"</script>\n",
			want: []finding.Finding{
				deadFinding("src/A.svelte", 4, "return"),
				deadFinding("src/A.svelte", 10, "return"),
			},
		},
		{
			name: "comment between return and call",
			source: "<script>\n" +
				"  function run() {\n" +
				"    return 1;\n" +
				"    // note\n" +
				"    log();\n" +
				"  }\n" +
				"</script>\n",
			want: []finding.Finding{deadFinding("src/A.svelte", 5, "return")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"src/A.svelte": testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), testCase.want)
		})
	}
}
