package steer

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func svelteEnv(servers map[string]string) fakeEnv {
	return fakeEnv{
		languages: map[language.ID]bool{language.Svelte: true}, servers: servers,
		lspArgs: []string{"svelte:svelte-ls,--stdio"},
	}
}

func TestGuide_SvelteLSMissingGivesNoSvelteLine(t *testing.T) {
	t.Parallel()

	env := svelteEnv(map[string]string{"agent-lsp": "lsp"})
	env.lspArgs = []string{"typescript:tsgo,--lsp,--stdio"}
	got, err := guideSteerer(t, env).SessionGuide()
	if err != nil {
		t.Fatal(err)
	}
	assertText(t, got, nil, []string{"Svelte", "mcp__lsp__"})
}

func TestGuide_Svelte(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		servers map[string]string
		want    []string
		lacks   []string
	}{
		{
			name:    "references and the check command, not a symbol search",
			servers: map[string]string{"agent-lsp": "lsp"},
			want: []string{
				"- Svelte: `mcp__lsp__find_references`", "`mcp__lsp__rename_symbol` to rename",
				"check with `svelte-check --workspace . --output machine`",
			},
			lacks: []string{"find_symbol", "svelte-autofixer", "list-sections"},
		},
		{
			name:    "the docs tools appear when the docs server is wired",
			servers: map[string]string{"agent-lsp": "lsp", "svelte-mcp": "svelte"},
			want: []string{
				"`mcp__svelte__list-sections`", "`mcp__svelte__get-documentation`",
				"`mcp__svelte__svelte-autofixer`",
			},
		},
		{
			name:    "the docs tools stand without the language server",
			servers: map[string]string{"svelte-mcp": "svelte"},
			want:    []string{"- Svelte: `mcp__svelte__list-sections`"},
			lacks:   []string{"find_references", "svelte-check"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := guideSteerer(t, svelteEnv(testCase.servers)).SessionGuide()
			if err != nil {
				t.Fatal(err)
			}
			assertText(t, got, testCase.want, testCase.lacks)
		})
	}
}

func TestCheckText_SvelteAlsoNamesTheAutofixerWhenWired(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		servers map[string]string
		want    []string
		lacks   []string
	}{
		{
			name:    "docs server wired",
			servers: map[string]string{"agent-lsp": "lsp", "svelte-mcp": "svelte"},
			want: []string{
				"svelte-check --workspace . --output machine", "`mcp__svelte__svelte-autofixer`",
			},
		},
		{
			name:    "docs server not wired",
			servers: map[string]string{"agent-lsp": "lsp"},
			want:    []string{"svelte-check --workspace . --output machine"},
			lacks:   []string{"svelte-autofixer"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := guideSteerer(t, svelteEnv(testCase.servers)).CheckText(language.Svelte)
			if err != nil {
				t.Fatal(err)
			}
			assertText(t, got, testCase.want, testCase.lacks)
		})
	}
}

func assertText(tb testing.TB, got string, want, lacks []string) {
	tb.Helper()
	for _, text := range want {
		if !strings.Contains(got, text) {
			tb.Errorf("text lacks %q: %s", text, got)
		}
	}
	for _, text := range lacks {
		if strings.Contains(got, text) {
			tb.Errorf("text holds %q: %s", text, got)
		}
	}
}

func TestSvelteRow_AvoidsWhatSvelteLSCannotAnswer(t *testing.T) {
	t.Parallel()

	row := svelteRow()
	if row.Rename != "rename_symbol" || row.Tools[0].Name != "find_references" {
		t.Fatalf("svelte row = %+v", row)
	}
	for _, tool := range row.Tools {
		if tool.Name == "find_symbol" || tool.Name == "go_to_symbol" {
			t.Errorf("svelte row names %s, which svelte-ls cannot answer", tool.Name)
		}
	}
	if !slices.Contains(row.Lang.Exts, ".svelte") {
		t.Errorf("exts = %v, want .svelte", row.Lang.Exts)
	}
	for _, listed := range Table() {
		if listed.Lang.ID == "svelte" && listed.Command != "agent-lsp" {
			t.Errorf("table svelte command = %q, want agent-lsp", listed.Command)
		}
	}
}
