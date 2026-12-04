package opencode

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

func TestWireConfig_PrunesManagedServersNoLongerServed(t *testing.T) {
	t.Parallel()

	const seed = `{"mcp":{
  "agent-lsp":{"type":"local","command":["agent-lsp","python:ty,server"],"enabled":true},
  "dart":{"type":"local","command":["dart","mcp-server"],"enabled":true},
  "other":{"type":"local","command":["other"],"enabled":true}}}`
	testCases := []struct {
		name     string
		servers  []mcpserver.Server
		wantKept []string
		wantGone []string
	}{
		{
			name:     "none served",
			wantKept: []string{"other"},
			wantGone: []string{"agent-lsp", "dart"},
		},
		{
			name: "dart still served",
			servers: []mcpserver.Server{
				{Name: "dart", Command: "dart", Args: []string{"mcp-server"}},
			},
			wantKept: []string{"other", "dart"},
			wantGone: []string{"agent-lsp"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			projectDir := t.TempDir()
			seedFile(t, filepath.Join(projectDir, configFile), seed)
			if err := WireConfig(projectDir, testCase.servers); err != nil {
				t.Fatalf("WireConfig: %v", err)
			}
			config := readConfig(t, projectDir)
			for _, name := range testCase.wantKept {
				if _, ok := config.MCP[name]; !ok {
					t.Errorf("%s was removed, got %v", name, config.MCP)
				}
			}
			for _, name := range testCase.wantGone {
				if _, ok := config.MCP[name]; ok {
					t.Errorf("%s still wired, got %v", name, slices.Sorted(maps.Keys(config.MCP)))
				}
			}
		})
	}
}

func TestWireConfig_KeepsAUserEntryThatReusesAManagedName(t *testing.T) {
	t.Parallel()

	projectDir := t.TempDir()
	seedFile(
		t,
		filepath.Join(projectDir, configFile),
		`{"mcp":{"agent-lsp":{"type":"local","command":["/opt/acme/agent-lsp-fork"],"enabled":true}}}`,
	)
	if err := WireConfig(projectDir, nil); err != nil {
		t.Fatalf("WireConfig: %v", err)
	}
	if _, ok := readConfig(t, projectDir).MCP["agent-lsp"]; !ok {
		t.Error("a user's own agent-lsp entry was removed")
	}
}

func TestWireConfigWithoutMCP_LeavesTheServersAlone(t *testing.T) {
	t.Parallel()

	projectDir := t.TempDir()
	seedFile(
		t,
		filepath.Join(projectDir, configFile),
		`{"mcp":{"agent-lsp":{"type":"local","command":["agent-lsp","python:ty,server"],"enabled":true}}}`,
	)
	if err := WireConfigWithoutMCP(projectDir); err != nil {
		t.Fatalf("WireConfigWithoutMCP: %v", err)
	}
	config := readConfig(t, projectDir)
	if _, ok := config.MCP["agent-lsp"]; !ok {
		t.Errorf("agent-lsp was removed under --no-mcp, got %v", config.MCP)
	}
	if !slices.Contains(config.Skills.Paths, SkillsSubdir) {
		t.Errorf("skills.paths missing %q, got %v", SkillsSubdir, config.Skills.Paths)
	}
}
