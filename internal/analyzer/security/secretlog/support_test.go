package secretlog

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeSkipsTestSupport(t *testing.T) {
	t.Parallel()

	const source = "export function run(token: string) {\n  console.log(token);\n}\n"
	testCases := []struct {
		name string
		path string
		want []string
	}{
		{name: "production", path: "src/a.mjs", want: []string{"src/a.mjs:2"}},
		{name: "live test tree", path: "web/livetest/a.mjs"},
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
