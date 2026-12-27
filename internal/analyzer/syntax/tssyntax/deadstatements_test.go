package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_DeadStatements(t *testing.T) {
	t.Parallel()

	const text = "<script context=\"module\">\n" +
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
		"</script>\n"
	got := summarizeText(t, syntax.Source{Path: "src/A.svelte"}, text).DeadStatements
	want := []syntax.DeadStatement{
		{Line: 4, Exit: syntax.Exit{Line: 3, Kind: syntax.ExitReturn, Token: "return"}},
		{Line: 10, Exit: syntax.Exit{Line: 9, Kind: syntax.ExitReturn, Token: "return"}},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("DeadStatements = %+v, want %+v", got, want)
	}
}
