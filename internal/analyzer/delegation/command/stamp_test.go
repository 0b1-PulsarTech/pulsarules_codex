package command

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestStampTool_NamesTheEntryOnEveryFinding(t *testing.T) {
	t.Parallel()

	got := stampTool("shellcheck", []finding.Finding{
		{AnalyzerID: "shellcheck/sc2086"}, {AnalyzerID: "shellcheck/failed"},
	})
	for _, hit := range got {
		if hit.Tool != "shellcheck" {
			t.Errorf("%s: Tool = %q, want shellcheck", hit.AnalyzerID, hit.Tool)
		}
	}
}
