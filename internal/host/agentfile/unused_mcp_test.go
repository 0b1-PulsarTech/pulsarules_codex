package agentfile

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestResolved_UnusedMCP(t *testing.T) {
	t.Parallel()

	req := request(t)
	req.MCPServers = []string{"dart", "gopls", "lific"}
	reviewer, ok := req.Index.Subagent("reviewer")
	if !ok {
		t.Fatal("reviewer subagent missing from the embedded knowledge")
	}
	testCases := []struct {
		name string
		host subagent.Host
		want []string
	}{
		{"claude denies the undeclared server", subagent.HostClaude, []string{"lific"}},
		{"opencode keeps every server", subagent.HostOpencode, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := resolved(req, testCase.host, reviewer).UnusedMCP
			if !slices.Equal(got, testCase.want) {
				t.Errorf("UnusedMCP = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestResolved_WildcardMCPDeniesNothing(t *testing.T) {
	t.Parallel()

	req := request(t)
	req.MCPServers = []string{"dart", "gopls", "svelte"}
	implementer, ok := req.Index.Subagent("implementer")
	if !ok {
		t.Fatal("implementer subagent missing from the embedded knowledge")
	}
	implementer.MCP = []string{"*"}
	if got := resolved(req, subagent.HostClaude, implementer).UnusedMCP; len(got) != 0 {
		t.Errorf("UnusedMCP = %v, want none for mcp: [*]", got)
	}
}
