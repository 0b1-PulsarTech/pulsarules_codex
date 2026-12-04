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
		Binary: "tsgo", Version: tsgoVersion, Floor: tsgoVersion, Probe: ProbeBuildInfo,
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

func TestRoutes_SvelteRunsOnTheSvelteLanguageServer(t *testing.T) {
	t.Parallel()

	route, ok := routes()[language.Svelte]
	if !ok || route.Server != AgentLSP {
		t.Fatalf("svelte route = %+v, %v; want agent-lsp", route, ok)
	}
	want := Pinned{
		Binary: "svelte-ls", Version: "0.18.8", Probe: ProbeVersionsFile,
		Key: "svelte-language-server", Install: svelteInstall,
	}
	if route.Backing.Pin != want {
		t.Errorf("pin = %+v, want %+v", route.Backing.Pin, want)
	}
	if got := route.Backing.arg(language.Svelte); got != "svelte:svelte-ls,--stdio" {
		t.Errorf("arg = %q, want svelte:svelte-ls,--stdio", got)
	}
}
