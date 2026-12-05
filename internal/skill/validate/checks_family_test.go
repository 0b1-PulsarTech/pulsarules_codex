package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestValidate_RunsFamilyChecks(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	base := filepath.Join(standards, "families", "demo")
	for _, dir := range []string{"rules", "patterns", "workflows"} {
		if err := os.MkdirAll(filepath.Join(standards, dir), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	if err := os.MkdirAll(filepath.Join(base, "go"), 0o755); err != nil {
		t.Fatalf("mkdir family: %v", err)
	}
	files := map[string]string{
		filepath.Join(standards, "skills.yaml"): "skills:\n  - id: s\n    name: S\n    description: d\n",
		filepath.Join(base, "base.md"): "---\nfamily: demo\nlanguages: [go]\n---\n\n## Applies to\n\n" +
			"See [[demo-go#nope]].\n\n## Clauses\n\n### one\n\nText.\n",
		filepath.Join(base, "go", "demo-go.md"): "---\nid: demo-go\ntarget: rules/demo-go.md\nname: D\n" +
			"description: d\n---\n\n# D\n\n> S.\n\n## Clauses\n\n### one\n",
	}
	for path, text := range files {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	result := Validate(idx)
	if !strings.Contains(strings.Join(result.Errors, "\n"), "[[demo-go#nope]]") {
		t.Errorf("Validate errors = %v, want the broken anchor", result.Errors)
	}
}
