package syntaxtest

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestTwins(t *testing.T) {
	t.Parallel()

	call := syntax.Part{
		Kind: syntax.PartCall, Text: "f(a)",
		Parts: []syntax.Part{{Kind: syntax.PartName, Text: "f"}},
	}
	got := append(Twins([]syntax.Twin{{
		Line: 1, ElseLine: 3, Condition: syntax.Part{Text: "ok"},
		Then: []syntax.Part{call, call}, Else: []syntax.Part{call}, Leave: syntax.ExitLoop,
	}}), Part(call))
	want := []string{
		`1/3 if ok {f(a); f(a)} else {f(a)} binds=[] leave="loop"`,
		`call:{f(a)}(name:{f})`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("rendered = %q, want %q", got, want)
	}
}
