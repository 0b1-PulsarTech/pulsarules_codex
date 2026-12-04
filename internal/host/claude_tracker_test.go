package host

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWireClaudeMCP_TrackerGoesToLocalScopeWhenClaudeIsPresent(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	rec := &recordingClaude{}
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.Claude = rec
	ctx.ClaudeJSON = filepath.Join(base, "none.json")
	ctx.TrackerMCP = true

	var report Report
	if err := wireClaudeMCP(ctx, filepath.Join(base, "skills"), &report); err != nil {
		t.Fatalf("wireClaudeMCP: %v", err)
	}

	_, statErr := os.Stat(filepath.Join(base, ".mcp.json"))
	if !slices.Contains(rec.added, "tracker") || statErr == nil {
		t.Errorf("added = %v, .mcp.json stat = %v; want the tracker in local scope only",
			rec.added, statErr)
	}
}
