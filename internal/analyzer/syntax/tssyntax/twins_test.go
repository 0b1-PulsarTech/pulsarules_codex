package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/syntaxtest"
)

func TestSummarize_Twins(t *testing.T) {
	t.Parallel()

	const text = "<script context=\"module\">\n" +
		"  if (ok) a(); else b();\n" +
		"</script>\n" +
		"<script>\n" +
		"  function add(ok) { if (ok) c.push(1); else d.push(1); }\n" +
		"</script>\n" +
		"{#if open}<p class=\"a\">x</p>{:else}<p class=\"b\">x</p>{/if}\n"
	got := syntaxtest.Twins(summarizeText(t, syntax.Source{Path: "src/A.svelte"}, text).Twins)
	want := []string{
		`2/2 if ok {a()} else {b()} binds=[] leave=""`,
		`5/5 if ok {c.push(1)} else {d.push(1)} binds=[] leave=""`,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Twins = %q, want %q", got, want)
	}
}
