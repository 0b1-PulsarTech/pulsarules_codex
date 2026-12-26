package pyfacts

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_UnorderedLoops(t *testing.T) {
	t.Parallel()

	file := collect(
		t,
		"def keys(items: set[str]):", "    out = []", "    for item in items:",
		"        out.append(item)", "    return out",
	)
	if !Caps.Has(syntax.CapUnorderedLoops) || len(file.UnorderedLoops) != 1 {
		t.Fatalf(
			"UnorderedLoops = %+v, has cap = %v",
			file.UnorderedLoops,
			Caps.Has(syntax.CapUnorderedLoops),
		)
	}
}
