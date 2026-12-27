package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_ImportsReachTheFile(t *testing.T) {
	t.Parallel()

	file := collect(t, "import os", "from . import sibling")
	want := []syntax.Import{
		{Literal: "os", Line: 1, Group: 0, Binds: "os="},
		{Literal: ".", Line: 2, Group: 2, Binds: "sibling=sibling"},
	}
	if !slices.Equal(file.Imports, want) {
		t.Fatalf("Imports = %+v, want %+v", file.Imports, want)
	}
	if len(file.ImportGroups) != 3 || !Caps.Has(syntax.CapImports) {
		t.Fatalf(
			"ImportGroups = %v, caps has imports = %v",
			file.ImportGroups,
			Caps.Has(syntax.CapImports),
		)
	}
}
