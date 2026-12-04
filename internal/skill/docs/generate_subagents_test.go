package docs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func agentFixture(tb testing.TB, agents map[string]string) (*knowledge.Index, *render.Renderer) {
	tb.Helper()

	root := tb.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	seedFile(tb, filepath.Join(standards, "skills.yaml"),
		"skills:\n  - id: project-router\n    name: R\n    description: d\n")
	seedFile(tb, filepath.Join(standards, "rules", "README.md"), "# r\n")
	seedFile(tb, filepath.Join(standards, "patterns", "README.md"), "# p\n")
	seedFile(tb, filepath.Join(standards, "workflows", "README.md"), "# w\n")
	for name, doc := range agents {
		seedFile(tb, filepath.Join(standards, "subagents", name+".md"), doc)
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	_, rnd := loadFixture(tb)
	return idx, rnd
}

func agentDoc(id, extra string) string {
	return "---\nid: " + id + "\nname: Scribe\ndescription: 'Writes notes: briefly.'\n" +
		"tier: fast\naccess: read-only\n" + extra + "---\n\n## Return contract\n\nReturn the notes.\n"
}

func TestGenerateSubagents(t *testing.T) {
	t.Parallel()

	idx, rnd := agentFixture(t, map[string]string{
		"scribe": agentDoc("scribe", ""), "clerk": agentDoc("clerk", ""),
	})
	out := t.TempDir()

	written, err := GenerateSubagents(idx, rnd, out)
	if err != nil {
		t.Fatalf("GenerateSubagents: %v", err)
	}
	want := []string{
		"claude/clerk.md", "codex/clerk.toml", "opencode/clerk.md",
		"claude/scribe.md", "codex/scribe.toml", "opencode/scribe.md",
		"cursor/clerk.md", "cursor/scribe.md",
		"antigravity/clerk.md", "antigravity/scribe.md",
	}
	slices.Sort(want)
	slices.Sort(written)
	if !slices.Equal(written, want) {
		t.Fatalf("written = %v, want %v", written, want)
	}
	for _, name := range want {
		content, readErr := os.ReadFile(filepath.Join(out, "subagents", filepath.FromSlash(name)))
		if readErr != nil || !strings.Contains(string(content), "Installed by pulsarules_cli") {
			t.Errorf("%s: err %v, content %q", name, readErr, content)
		}
	}
	for _, host := range subagent.Hosts() {
		if _, statErr := os.Stat(filepath.Join(out, "subagents", string(host))); statErr != nil {
			t.Errorf("host dir %s: %v", host, statErr)
		}
	}
}

func TestGenerateSubagents_NoAgentsWritesNothing(t *testing.T) {
	t.Parallel()

	idx, rnd := agentFixture(t, nil)
	out := t.TempDir()
	written, err := GenerateSubagents(idx, rnd, out)
	if err != nil || len(written) != 0 {
		t.Fatalf("written = %v, err = %v", written, err)
	}
	if _, statErr := os.Stat(filepath.Join(out, "subagents")); !os.IsNotExist(statErr) {
		t.Errorf("subagents dir should not exist, stat err = %v", statErr)
	}
}

func TestGenerateSubagents_RenderFailure(t *testing.T) {
	t.Parallel()

	idx, rnd := agentFixture(t, map[string]string{
		"scribe": agentDoc("scribe", "compose_rules: [nope]\n"),
	})
	if _, err := GenerateSubagents(idx, rnd, t.TempDir()); err == nil ||
		!strings.Contains(err.Error(), `"scribe"`) {
		t.Fatalf("err = %v, want a failure naming the agent", err)
	}
}
