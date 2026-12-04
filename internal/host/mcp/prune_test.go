package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func seedServers(tb testing.TB, repoDir string, servers map[string]serverEntry) {
	tb.Helper()
	raw, err := json.Marshal(map[string]any{"mcpServers": servers})
	if err != nil {
		tb.Fatalf("marshal seed: %v", err)
	}
	if err = os.WriteFile(filepath.Join(repoDir, ".mcp.json"), raw, 0o600); err != nil {
		tb.Fatalf("seed .mcp.json: %v", err)
	}
}

func serverNamesIn(tb testing.TB, repoDir string) []string {
	tb.Helper()
	raw, err := os.ReadFile(filepath.Join(repoDir, ".mcp.json")) //nolint:gosec // temp dir.
	if err != nil {
		tb.Fatalf("read .mcp.json: %v", err)
	}
	var config struct {
		MCPServers map[string]json.RawMessage `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &config); err != nil {
		tb.Fatalf("parse .mcp.json: %v", err)
	}
	names := make([]string, 0, len(config.MCPServers))
	for name := range config.MCPServers {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func TestWrite_PrunesManagedEntriesAbsentFromThePlan(t *testing.T) {
	t.Parallel()

	agent := mcpserver.Server{Name: "agent-lsp", Command: "agent-lsp"}
	testCases := []struct {
		name    string
		servers []mcpserver.Server
		want    []string
	}{
		{
			name:    "our gopls goes when the plan no longer holds it",
			servers: []mcpserver.Server{agent},
			want:    []string{"agent-lsp", "dart", "other"},
		},
		{
			name: "an empty plan still prunes ours",
			want: []string{"dart", "other"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			seedServers(t, repoDir, map[string]serverEntry{
				"gopls":     {Command: "gopls", Args: []string{"mcp"}, Cwd: repoDir},
				"dart":      {Command: "dart", Args: []string{"mcp-server"}, Cwd: "/work/acme"},
				"other":     {Command: "other-mcp", Cwd: repoDir},
				"agent-lsp": {Command: "agent-lsp", Cwd: repoDir},
			})
			if _, _, err := Write(repoDir, testCase.servers, gitignore.ModeGitignore); err != nil {
				t.Fatalf("Write: %v", err)
			}
			if got := serverNamesIn(t, repoDir); !slices.Equal(got, testCase.want) {
				t.Errorf("servers = %v, want %v", got, testCase.want)
			}
		})
	}
}
