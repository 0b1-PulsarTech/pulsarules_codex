package doc

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyze_PythonModuleDocstringBelongsToTopOfFile(t *testing.T) {
	t.Parallel()

	const content = "\"\"\"Helpers.\"\"\"\n\ndef load():\n    \"\"\"Load it.\"\"\"\n"
	ctx := langfixture.Context(t, map[string]string{"app/doc.py": content})
	want := []string{"app/doc.py:4"}
	if got := langfixture.Spots(NewAnalyzer().Analyze(ctx)); !slices.Equal(got, want) {
		t.Fatalf("Analyze() = %v, want %v", got, want)
	}
}
