package steer

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestCapabilityDenial_DeniesPositionlessToolsByNameWhenSvelteIsWired(t *testing.T) {
	t.Parallel()

	svelteArgs := []string{"python:ty,server", "svelte:svelte-ls,--stdio"}
	tsArgs := []string{"typescript:tsgo,--lsp,--stdio"}
	testCases := []struct {
		name string
		args []string
		tool string
		file string
		want []string
	}{
		{
			name: "find_symbol without a file_path",
			args: svelteArgs,
			tool: "mcp__lsp__find_symbol",
			want: []string{
				"`mcp__lsp__find_symbol`",
				"`mcp__lsp__find_references`",
				"position_pattern",
			},
		},
		{
			name: "go_to_symbol without a file_path", args: svelteArgs,
			tool: "mcp__lsp__go_to_symbol",
			want: []string{"`mcp__lsp__go_to_symbol`", "`mcp__lsp__find_references`"},
		},
		{
			name: "svelte not wired",
			args: []string{"python:ty,server"},
			tool: "mcp__lsp__find_symbol",
		},
		{name: "a typescript-only project", args: tsArgs, tool: "mcp__lsp__find_symbol"},
		{name: "no agent-lsp args", tool: "mcp__lsp__go_to_symbol"},
		{name: "find_references stays open", args: svelteArgs, tool: "mcp__lsp__find_references"},
		{name: "another server's tool", args: svelteArgs, tool: "mcp__other__find_symbol"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			env := fakeEnv{
				languages: map[language.ID]bool{language.Svelte: true},
				servers:   map[string]string{"agent-lsp": "lsp"},
				lspArgs:   testCase.args,
			}
			got, err := guideSteerer(t, env).CapabilityDenial("lsp", testCase.tool, testCase.file)
			if err != nil {
				t.Fatal(err)
			}
			if len(testCase.want) == 0 && got != "" {
				t.Fatalf("denial = %q, want none", got)
			}
			for _, text := range testCase.want {
				if !strings.Contains(got, text) {
					t.Errorf("denial %q lacks %q", got, text)
				}
			}
		})
	}
}

func TestCapabilityDenial_KeepsFindSymbolForOtherServedLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		languages map[language.ID]bool
		args      []string
		wantDeny  bool
	}{
		{
			name:      "svelte beside typescript",
			languages: map[language.ID]bool{language.Svelte: true, language.TypeScript: true},
			args:      []string{"typescript:tsgo,--lsp,--stdio", "svelte:svelte-ls,--stdio"},
		},
		{
			name:      "svelte beside python",
			languages: map[language.ID]bool{language.Svelte: true, language.Python: true},
			args:      []string{"python:ty,server", "svelte:svelte-ls,--stdio"},
		},
		{
			name:      "svelte alone",
			languages: map[language.ID]bool{language.Svelte: true},
			args:      []string{"svelte:svelte-ls,--stdio"},
			wantDeny:  true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			env := fakeEnv{
				languages: testCase.languages,
				servers:   map[string]string{"agent-lsp": "lsp"},
				lspArgs:   testCase.args,
			}
			got, err := guideSteerer(t, env).CapabilityDenial("lsp", "mcp__lsp__find_symbol", "")
			if err != nil {
				t.Fatal(err)
			}
			if denied := got != ""; denied != testCase.wantDeny {
				t.Errorf("denied = %v, want %v: %q", denied, testCase.wantDeny, got)
			}
		})
	}
}
