package mcpserver

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	tsgoVersion = "v0.0.0-20260820064610-89d5d5b2849a"
)

func tsgoPin() Pinned {
	return Pinned{
		Binary: "tsgo", Version: tsgoVersion, Probe: ProbeBuildInfo,
		Install: "go install github.com/microsoft/typescript-go/cmd/tsgo@{version}",
	}
}

func TestRoutes_TypeScriptAndJavaScriptRunOnTsgo(t *testing.T) {
	t.Parallel()

	for _, id := range []language.ID{language.TypeScript, language.JavaScript} {
		route := routes()[id]
		if route.Server != AgentLSP {
			t.Errorf("%s server = %q, want %q", id, route.Server, AgentLSP)
		}
		if route.Backing.Pin != tsgoPin() {
			t.Errorf("%s pin = %+v, want %+v", id, route.Backing.Pin, tsgoPin())
		}
		if !slices.Equal(route.Backing.Args, []string{"--lsp", "--stdio"}) {
			t.Errorf("%s args = %v", id, route.Backing.Args)
		}
		want := string(id) + ":tsgo,--lsp,--stdio"
		if got := route.Backing.arg(id); got != want {
			t.Errorf("%s arg = %q, want %q", id, got, want)
		}
	}
}

func TestRoutes_SvelteHasNoRoute(t *testing.T) {
	t.Parallel()

	if _, ok := routes()[language.Svelte]; ok {
		t.Error("svelte must stay without an MCP route")
	}
}
