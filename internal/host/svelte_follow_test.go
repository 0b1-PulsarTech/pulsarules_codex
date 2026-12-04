package host

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

type wiredServer struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func wiredServers(tb testing.TB, base string) map[string]wiredServer {
	tb.Helper()
	raw, err := os.ReadFile(filepath.Join(base, ".mcp.json")) //nolint:gosec // a temp dir.
	if err != nil {
		tb.Fatalf("read .mcp.json: %v", err)
	}
	var doc struct {
		Servers map[string]wiredServer `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		tb.Fatalf("parse .mcp.json: %v", err)
	}
	return doc.Servers
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestSvelteInstall_WiresTheLanguageServerAndTheDocsServer(t *testing.T) {
	testCases := []struct {
		name     string
		tools    []string
		settings mcpserver.Settings
		wantArgs []string
		wantDocs bool
		wantLSP  int
	}{
		{
			name:     "node language server and docs server",
			tools:    []string{"agent-lsp", "svelte-ls", "svelte-mcp", "tsgo"},
			wantArgs: []string{"svelte:svelte-ls,--stdio", "typescript:tsgo,--lsp,--stdio"},
			wantDocs: true, wantLSP: 7,
		},
		{
			name:     "bun variant",
			tools:    []string{"agent-lsp", "svelte-ls-bun", "svelte-mcp", "tsgo"},
			settings: mcpserver.Settings{"svelte": {Runtime: "bun"}},
			wantArgs: []string{"svelte:svelte-ls-bun,--stdio", "typescript:tsgo,--lsp,--stdio"},
			wantDocs: true, wantLSP: 7,
		},
		{
			name:     "no docs server on PATH",
			tools:    []string{"agent-lsp", "svelte-ls", "tsgo"},
			wantArgs: []string{"svelte:svelte-ls,--stdio", "typescript:tsgo,--lsp,--stdio"},
			wantLSP:  7,
		},
	}
	for _, testCase := range testCases {
		//nolint:paralleltest // shares the process PATH.
		t.Run(testCase.name, func(t *testing.T) {
			fakeToolsOnPath(t, testCase.tools...)
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.NoMCP = false
			ctx.Languages = detect.NewSet(language.Svelte, language.TypeScript)
			ctx.MCPSettings = testCase.settings
			if _, err := (claudeTarget{}).Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			servers := wiredServers(t, base)
			if got := servers["agent-lsp"].Args; !slices.Equal(got, testCase.wantArgs) {
				t.Errorf("agent-lsp args = %v, want %v", got, testCase.wantArgs)
			}
			docs, hasDocs := servers["svelte"]
			if hasDocs != testCase.wantDocs || (hasDocs && docs.Command != "svelte-mcp") {
				t.Errorf(
					"svelte server = %+v (wired %v), want wired %v",
					docs,
					hasDocs,
					testCase.wantDocs,
				)
			}
			skillsDir := filepath.Join(base, ".claude", "skills")
			if got := len(lspSkillDirs(t, skillsDir)); got != testCase.wantLSP {
				t.Errorf("installed %d lsp skills, want %d", got, testCase.wantLSP)
			}
			if !navigationInstalled(t, skillsDir) {
				t.Error("agent-lsp-navigation not installed for a served Svelte project")
			}
		})
	}
}
