package validate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/guardcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

func copyKnowledge(tb testing.TB) string {
	tb.Helper()

	const sourceKnowledge = "../../../knowledge"

	root := tb.TempDir()
	if err := os.CopyFS(filepath.Join(root, "knowledge"), os.DirFS(sourceKnowledge)); err != nil {
		tb.Fatalf("copy knowledge: %v", err)
	}
	return root
}

func dropFirstBlock(tb testing.TB, path string) {
	tb.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("read %s: %v", path, err)
	}
	const fence = "```"
	text := string(raw)
	start := strings.Index(text, fence)
	end := strings.Index(text[start+len(fence):], fence)
	if start < 0 || end < 0 {
		tb.Fatalf("%s holds no fenced block", path)
	}
	cut := start + len(fence) + end + len(fence)
	if err = os.WriteFile(path, []byte(text[:start]+text[cut:]), 0o600); err != nil {
		tb.Fatalf("write %s: %v", path, err)
	}
}

func loadFrom(
	tb testing.TB, root string,
) (*knowledge.Index, templates.Set, *render.Renderer) {
	tb.Helper()

	idx, assets, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load %s: %v", root, err)
	}
	rnd, err := render.NewRenderer(
		assets, render.WithAnalyzerLanguages(registry.AnalyzerLanguages),
	)
	if err != nil {
		tb.Fatalf("NewRenderer: %v", err)
	}
	return idx, assets, rnd
}

func TestCommand_RunCatchesADeletedBlockWhateverTheWorkingDirectory(t *testing.T) {
	t.Parallel()

	root := copyKnowledge(t)
	dropFirstBlock(t, filepath.Join(root, "knowledge/standards/families/grpc/go/grpc.examples.md"))
	idx, assets, rnd := loadFrom(t, root)
	cmd := &Command{}

	err := cmd.Run(idx, assets, rnd, root)
	if err == nil || !strings.Contains(err.Error(), "validation failed") {
		t.Fatalf("Run = %v, want a validation failure for the deleted block", err)
	}
}

func TestCommand_RunRefusesToUpdateTheEmbeddedManifest(t *testing.T) {
	t.Parallel()

	idx, assets, rnd := loadKnowledge(t)
	cmd := &Command{update: true}

	if err := cmd.Run(idx, assets, rnd, ""); !errors.Is(err, guardcheck.ErrEmbeddedManifest) {
		t.Errorf("Run = %v, want %v", err, guardcheck.ErrEmbeddedManifest)
	}
}

func TestCommand_RunFailsWithoutAManifest(t *testing.T) {
	t.Parallel()

	root := copyKnowledge(t)
	if err := os.Remove(filepath.Join(root, "knowledge", knowledge.ManifestFile)); err != nil {
		t.Fatalf("remove: %v", err)
	}
	idx, assets, rnd := loadFrom(t, root)
	var stderr strings.Builder
	cmd := &Command{stderr: &stderr}

	err := cmd.Run(idx, assets, rnd, root)
	if err == nil || !strings.Contains(stderr.String(), "guarantee manifest") {
		t.Errorf("Run = %v, stderr = %.200q, want a missing-manifest failure", err, stderr.String())
	}
}
