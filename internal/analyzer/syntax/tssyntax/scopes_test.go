package tssyntax

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_ScopesAcrossSvelteScripts(t *testing.T) {
	t.Parallel()

	const text = "<script context=\"module\">\n" +
		"  function first(value) { if (value) { const inner = 1; } }\n" +
		"</script>\n" +
		"<script>\n" +
		"  function second(value) { if (value) { const inner = 2; } }\n" +
		"</script>\n"
	got := summarizeText(t, syntax.Source{Path: "src/A.svelte"}, text).Scopes
	if len(got) != 4 {
		t.Fatalf("scopes = %+v, want four", got)
	}
	for idx, scope := range got {
		if scope.ID != idx+1 {
			t.Fatalf("scope %d has ID %d, want %d", idx, scope.ID, idx+1)
		}
	}
	if got[3].Parent != 3 || got[3].Names[0].Seq <= got[1].Names[0].Seq {
		t.Fatalf("second script scope = %+v, want parent 3 and a later seq", got[3])
	}
}
