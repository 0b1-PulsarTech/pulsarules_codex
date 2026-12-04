package host

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

func TestWriteMCPServers_WarnsWhenUserOwnsTheServer(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	mcpPath := filepath.Join(base, ".mcp.json")
	seed := `{"mcpServers":{"gopls":{"command":"mine"}}}`
	if err := os.WriteFile(mcpPath, []byte(seed), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	ctx := newTestContext(t, base, nil)
	plan := mcpserver.Plan{Servers: []mcpserver.Server{
		{Name: "gopls", Command: "gopls", Args: []string{"mcp"}},
	}}

	var report Report
	wired, err := writeMCPServers(ctx, plan, &report)
	if err != nil {
		t.Fatalf("writeMCPServers: %v", err)
	}
	if len(wired) != 0 {
		t.Errorf("wired = %v, want none", wired)
	}
	want := mcpPath + " already defines gopls; left that server alone"
	if len(report.Warnings) != 1 || report.Warnings[0] != want {
		t.Errorf("Warnings = %q, want [%q]", report.Warnings, want)
	}
}
