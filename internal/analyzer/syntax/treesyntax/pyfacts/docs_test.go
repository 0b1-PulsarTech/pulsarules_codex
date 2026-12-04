package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_DocSitesReachTheFile(t *testing.T) {
	t.Parallel()

	file := collect(t, "def run():", `    """Run."""`)
	want := []syntax.DocSite{{Symbol: "run", Kind: syntax.DocFunction, Line: 2}}
	if !slices.Equal(file.DocSites, want) || !Caps.Has(syntax.CapDocs) {
		t.Fatalf("DocSites = %+v, has docs cap = %v", file.DocSites, Caps.Has(syntax.CapDocs))
	}
}
