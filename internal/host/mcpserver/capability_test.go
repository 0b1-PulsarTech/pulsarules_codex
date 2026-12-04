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
		wantAllowed  []string
		wantFallback string
	}{
		{
			name: "ty diagnostics and previews are trusted", server: "agent-lsp",
			lang:        language.Python,
			wantAllowed: []string{"get_diagnostics", "preview_edit", "find_references"},
		},
		{
			name: "svelte has no capability row", server: "agent-lsp", lang: language.Svelte,
			wantAllowed: []string{"get_diagnostics"},
		},
		{
			name: "an unverified backing server blocks the same tools", server: "agent-lsp",
			lang:         language.TypeScript,
			wantDenied:   []string{"get_diagnostics", "simulate_edit"},
			wantAllowed:  []string{"find_references"},
			wantFallback: "tsgo --noEmit",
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
			for _, tool := range testCase.wantAllowed {
				if slices.Contains(got.Deny, tool) {
					t.Errorf("Deny %v holds %q", got.Deny, tool)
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
		{language.TypeScript, "tsgo --noEmit"},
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
