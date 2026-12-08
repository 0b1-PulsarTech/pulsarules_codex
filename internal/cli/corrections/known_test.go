package corrections

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/correction"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
)

func TestKnownFrom(t *testing.T) {
	t.Parallel()

	listings := []registry.Listing{
		{ID: "doc-comment", Rule: "go-style"},
		{ID: "body-header-comment", Rule: "go-style"},
		{ID: "no-rule"},
	}
	want := []correction.Known{
		{ID: "body-header-comment", Kind: correction.KindAnalyzer},
		{ID: "doc-comment", Kind: correction.KindAnalyzer},
		{ID: "go-style", Kind: correction.KindRule},
		{ID: "no-rule", Kind: correction.KindAnalyzer},
	}

	if got := KnownFrom(listings); !slices.Equal(got, want) {
		t.Fatalf("KnownFrom() = %+v, want %+v", got, want)
	}
}
