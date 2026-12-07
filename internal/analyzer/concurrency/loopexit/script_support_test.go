package loopexit

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeScriptSkipsTestSupport(t *testing.T) {
	t.Parallel()

	const source = "export function boot() {\n" +
		"  window.addEventListener('pageshow', () => {});\n" +
		"}\n"
	testCases := []struct {
		name string
		path string
		want []string
	}{
		{name: "live browser script in a test tree", path: "web/livetest/boot.mjs"},
		{name: "tests tree script", path: "tests/e2e/boot.mjs"},
		{name: "production script", path: "web/src/boot.mjs", want: []string{"web/src/boot.mjs:2"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{testCase.path: source}
			got := langfixture.Spots(NewAnalyzer().Analyze(langfixture.Context(t, files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
