package steer

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type fakeEnv struct {
	languages map[language.ID]bool
	servers   map[string]string
	lspArgs   []string
	cfg       hookcfg.PreSearch
	deferred  map[string]bool
}

func (env fakeEnv) Deferred(_ projectfacts.Host, command string) bool {
	return env.deferred[command]
}

func (env fakeEnv) ServerArgs(_ projectfacts.Host, command string) []string {
	if command == "agent-lsp" {
		return env.lspArgs
	}
	return nil
}

func (env fakeEnv) HasLanguage(id language.ID) bool { return env.languages[id] }

func (env fakeEnv) PreSearch() hookcfg.PreSearch { return env.cfg }

func (env fakeEnv) Steering() hookcfg.Steering { return hookcfg.Steering{} }

func (env fakeEnv) ServerFor(_ projectfacts.Host, command string) (string, bool) {
	server, ok := env.servers[command]
	return server, ok
}

func (env fakeEnv) Resolve(string, string) (string, bool) { return "", false }

func (env fakeEnv) Worktree(string, string) (Linked, bool) { return Linked{}, false }

func (env fakeEnv) Source(string, string) (SourceFile, bool) { return SourceFile{}, false }

func (env fakeEnv) NearestLanguage(string, []string) (string, bool) { return "", false }

func guideSteerer(t *testing.T, env fakeEnv) *Steerer {
	t.Helper()
	_, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	return New(Deps{Env: env, Templates: templates.New(assets)})
}

func TestGuide_GoAndPythonProject(t *testing.T) {
	t.Parallel()

	env := fakeEnv{
		languages: map[language.ID]bool{language.Go: true, language.Python: true},
		servers:   map[string]string{"gopls": "gopls", "agent-lsp": "agent-lsp"},
		lspArgs:   []string{"python:ty,server"},
	}
	got, err := guideSteerer(t, env).SessionGuide()
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"Code tools wired for this project, prefer them to grep, find and hand edits:",
		"- Go: `mcp__gopls__go_search` to find a symbol, `mcp__gopls__go_symbol_references` " +
			"before changing one, `mcp__gopls__go_rename_symbol` to rename; " +
			"after an edit check with `mcp__gopls__go_diagnostics`.",
		"- Python: `mcp__agent-lsp__find_symbol` to find a symbol, " +
			"`mcp__agent-lsp__find_references` before changing one, " +
			"`mcp__agent-lsp__rename_symbol` to rename; " +
			"after an edit check with `mcp__agent-lsp__get_diagnostics`.",
	}, "\n")
	if got != want {
		t.Fatalf("guide:\n%s\nwant:\n%s", got, want)
	}
}

func TestGuide_Cases(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		env      fakeEnv
		subagent bool
		want     []string
		lacks    []string
	}{
		{
			name:  "no wired server gives nothing",
			env:   fakeEnv{languages: map[language.ID]bool{language.Go: true}},
			lacks: []string{"Go"},
		},
		{
			name: "typescript names its command, not a denied tool",
			env: fakeEnv{
				languages: map[language.ID]bool{language.TypeScript: true},
				servers:   map[string]string{"agent-lsp": "lsp"},
				lspArgs:   []string{"typescript:tsgo,--lsp,--stdio"},
			},
			want:  []string{"mcp__lsp__find_symbol", "check with `tsgo --noEmit`"},
			lacks: []string{"get_diagnostics"},
		},
		{
			name: "level off silences the guide",
			env: fakeEnv{
				languages: map[language.ID]bool{language.Go: true},
				servers:   map[string]string{"gopls": "gopls"},
				cfg:       hookcfg.PreSearch{}.WithLevel(hookcfg.LevelOff),
			},
			lacks: []string{"Go"},
		},
		{
			name: "subagents opted out",
			env: fakeEnv{
				languages: map[language.ID]bool{language.Go: true},
				servers:   map[string]string{"gopls": "gopls"},
				cfg:       hookcfg.PreSearch{Subagents: new(false)},
			},
			subagent: true,
			lacks:    []string{"Go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			steerer := guideSteerer(t, testCase.env)
			guide := steerer.SessionGuide
			if testCase.subagent {
				guide = steerer.SubagentGuide
			}
			got, err := guide()
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range testCase.want {
				if !strings.Contains(got, want) {
					t.Errorf("guide lacks %q:\n%s", want, got)
				}
			}
			for _, unwanted := range testCase.lacks {
				if strings.Contains(got, unwanted) {
					t.Errorf("guide holds %q:\n%s", unwanted, got)
				}
			}
			if lines := strings.Count(got, "\n") + 1; lines > 12 {
				t.Errorf("guide has %d lines, want at most 12", lines)
			}
		})
	}
}

func TestGuide_TyMissingLeavesPythonOutWhileOtherServersStay(t *testing.T) {
	t.Parallel()

	env := fakeEnv{
		languages: map[language.ID]bool{language.Go: true, language.Python: true},
		servers:   map[string]string{"gopls": "gopls", "agent-lsp": "lsp"},
		lspArgs:   []string{"typescript:tsgo,--lsp,--stdio"},
	}
	got, err := guideSteerer(t, env).SessionGuide()
	if err != nil {
		t.Fatal(err)
	}
	assertText(t, got, []string{"- Go:"}, []string{"Python", "mcp__lsp__"})
}
