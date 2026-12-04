package mcp

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func writeGopls(t *testing.T, repoDir string) []string {
	t.Helper()
	_, clashed, err := Write(repoDir, goServers(), gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	return clashed
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestWriteKeepsAUserServerOfOurName(t *testing.T) {
	fakeOnPath(t, "gopls")
	const seed = "{\n  \"mcpServers\": {\n    \"gopls\": {\n      \"command\": " +
		"\"/opt/acme/gopls\",\n      \"args\": [\n        \"serve\"\n      ]\n    }\n  }\n}\n"
	repoDir := t.TempDir()
	path := filepath.Join(repoDir, ".mcp.json")
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	for range 2 {
		if clashed := writeGopls(t, repoDir); !slices.Equal(clashed, []string{"gopls"}) {
			t.Errorf("clashed = %v, want [gopls]", clashed)
		}
	}
	if _, err := Remove(repoDir); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	got, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil || string(got) != seed {
		t.Errorf("file = %q (%v), want the user's file byte-identical", got, err)
	}
}
