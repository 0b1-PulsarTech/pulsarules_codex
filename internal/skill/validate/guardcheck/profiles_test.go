package guardcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func copiedRoot(tb testing.TB) string {
	tb.Helper()

	const sourceKnowledge = "../../../../knowledge"

	root := tb.TempDir()
	if err := os.CopyFS(filepath.Join(root, "knowledge"), os.DirFS(sourceKnowledge)); err != nil {
		tb.Fatalf("copy knowledge: %v", err)
	}
	return root
}

func loadRoot(tb testing.TB, root string) (*knowledge.Index, *render.Renderer) {
	tb.Helper()

	idx, assets, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	rnd, err := render.NewRenderer(
		assets, render.WithAnalyzerLanguages(registry.AnalyzerLanguages),
	)
	if err != nil {
		tb.Fatalf("NewRenderer: %v", err)
	}
	return idx, rnd
}

func TestCollect_GuardsBlocksThatOnlyAProfileRenders(t *testing.T) {
	t.Parallel()

	intactRoot := copiedRoot(t)
	intactIdx, intactRnd := loadRoot(t, intactRoot)
	saved, err := Collect(intactIdx, intactRnd, intactRoot)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	root := copiedRoot(t)
	path := filepath.Join(
		root, "knowledge/standards/families/code-placement-monorepo/go/",
		"code-placement-monorepo.examples.md",
	)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	text := string(raw)
	start := strings.Index(text, "```")
	end := start + 3 + strings.Index(text[start+3:], "```") + 3
	if err = os.WriteFile(path, []byte(text[:start]+text[end:]), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	idx, rnd := loadRoot(t, root)

	current, err := Collect(idx, rnd, root)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	got := Lost(saved, current)
	if len(got) == 0 {
		t.Error("Lost = none, want the deleted monorepo block reported")
	}
}
