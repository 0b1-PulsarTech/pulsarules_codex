package mcpserver

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestCapabilityFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		server       string
		lang         language.ID
		wantDenied   []string
		wantByName   []string
		wantAllowed  []string
		wantFallback string
	}{
		{
			name: "ty diagnostics and previews are trusted", server: "agent-lsp",
			lang:        language.Python,
			wantAllowed: []string{"get_diagnostics", "preview_edit", "find_references"},
		},
		{
			name:   "svelte-ls publishes no diagnostics and exits on a symbol search",
			server: "agent-lsp", lang: language.Svelte,
			wantDenied:   []string{"get_diagnostics", "preview_edit", "simulate_edit"},
			wantByName:   []string{"go_to_symbol", "find_symbol"},
			wantAllowed:  []string{"find_references", "rename_symbol", "inspect_symbol"},
			wantFallback: "svelte-check --workspace . --output machine",
		},
		{
			name: "tsgo diagnostics are trusted, its previews are not", server: "agent-lsp",
			lang:         language.TypeScript,
			wantDenied:   []string{"preview_edit", "safe_apply_edit", "simulate_edit"},
			wantAllowed:  []string{"get_diagnostics", "find_references"},
			wantFallback: "tsgo --noEmit",
		},
		{
			name: "javascript shares the typescript row", server: "agent-lsp",
			lang:         language.JavaScript,
			wantDenied:   []string{"preview_edit", "safe_apply_edit", "simulate_edit"},
			wantAllowed:  []string{"get_diagnostics", "find_references"},
			wantFallback: "tsgo --noEmit",
		},
		{
			name: "rust diagnostics stay unverified", server: "agent-lsp",
			lang:         language.Rust,
			wantDenied:   []string{"get_diagnostics", "preview_edit"},
			wantFallback: "cargo check",
		},
		{
			name: "a dedicated server blocks nothing", server: "gopls", lang: language.Go,
			wantAllowed: []string{"go_diagnostics"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := CapabilityFor(testCase.server, testCase.lang)
			for _, tool := range testCase.wantDenied {
				if !slices.Contains(got.Deny, tool) {
					t.Errorf("Deny %v lacks %q", got.Deny, tool)
				}
			}
			for _, tool := range testCase.wantByName {
				if !slices.Contains(got.DenyByName, tool) || slices.Contains(got.Deny, tool) {
					t.Errorf(
						"DenyByName %v, Deny %v: want %q by name only",
						got.DenyByName,
						got.Deny,
						tool,
					)
				}
			}
			for _, tool := range testCase.wantAllowed {
				if slices.Contains(got.Deny, tool) || slices.Contains(got.DenyByName, tool) {
					t.Errorf("Deny %v or DenyByName %v holds %q", got.Deny, got.DenyByName, tool)
				}
			}
			if got.Fallback != testCase.wantFallback {
				t.Errorf("Fallback = %q, want %q", got.Fallback, testCase.wantFallback)
			}
		})
	}
}

func TestDiagnosticsFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		lang language.ID
		want string
	}{
		{language.Go, "mcp__gopls__go_diagnostics"},
		{language.Dart, "mcp__dart__analyze_files"},
		{language.Python, "mcp__agent-lsp__get_diagnostics"},
		{language.TypeScript, "mcp__agent-lsp__get_diagnostics"},
		{language.JavaScript, "mcp__agent-lsp__get_diagnostics"},
		{language.Rust, "cargo check"},
		{language.Svelte, "svelte-check --workspace . --output machine"},
		{language.ID("acme"), ""},
	}
	for _, testCase := range testCases {
		t.Run(string(testCase.lang), func(t *testing.T) {
			t.Parallel()

			if got := DiagnosticsFor(testCase.lang); got != testCase.want {
				t.Errorf("DiagnosticsFor(%q) = %q, want %q", testCase.lang, got, testCase.want)
			}
		})
	}
}
