package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_SelfPairs(t *testing.T) {
	t.Parallel()

	const text = "<script context=\"module\">\n" +
		"  const same = user.id === user.id;\n" +
		"</script>\n" +
		"<script>\n" +
		"  function rename(name) { name = name; }\n" +
		"</script>\n"
	got := summarizeText(t, syntax.Source{Path: "src/A.svelte"}, text).SelfPairs
	want := []syntax.SelfPair{
		{Line: 2, Op: "===", Text: "user.id"},
		{Line: 5, Op: "=", Text: "name", Plain: true},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("SelfPairs = %+v, want %+v", got, want)
	}
}
