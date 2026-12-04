package mcp

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
)

func TestRenderServers_ServerWithoutArgsGetsAnEmptyArray(t *testing.T) {
	t.Parallel()

	rendered, err := renderServers("/work/acme", []mcpserver.Server{
		{Name: "svelte", Command: "svelte-mcp"},
	})
	if err != nil {
		t.Fatalf("renderServers: %v", err)
	}
	got := string(rendered["svelte"])
	if !strings.Contains(got, `"args":[]`) {
		t.Errorf("entry = %s, want an empty args array", got)
	}
}
