package steer

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

type fakeEnv struct {
	languages map[language.ID]bool
	servers   map[string]string
	cfg       hookcfg.PreSearch
}

func (env fakeEnv) HasLanguage(id language.ID) bool { return env.languages[id] }

func (env fakeEnv) PreSearch() hookcfg.PreSearch { return env.cfg }

func (env fakeEnv) ServerFor(_ projectfacts.Host, command string) (string, bool) {
	server, ok := env.servers[command]
	return server, ok
}

func (env fakeEnv) Resolve(string, string) (string, bool) { return "", false }

func (env fakeEnv) NearestLanguage(string, []string) (string, bool) { return "", false }

func TestSteerer_Present(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		steer *Steerer
		agent string
		want  []string
	}{
		{"nil steerer", nil, "", nil},
		{"no env", New(Deps{}), "", nil},
		{
			"go with its server",
			New(Deps{Env: fakeEnv{
				languages: map[language.ID]bool{language.Go: true},
				servers:   map[string]string{"gopls": "nav"},
			}}),
			"",
			[]string{"mcp__nav__go_search", "mcp__nav__go_symbol_references"},
		},
		{
			"go without its server",
			New(Deps{Env: fakeEnv{languages: map[language.ID]bool{language.Go: true}}}),
			"",
			nil,
		},
		{
			"server but no go in the project",
			New(Deps{Env: fakeEnv{servers: map[string]string{"gopls": "nav"}}}),
			"",
			nil,
		},
		{
			"language switched off",
			New(Deps{Env: fakeEnv{
				languages: map[language.ID]bool{language.Go: true},
				servers:   map[string]string{"gopls": "nav"},
				cfg: hookcfg.PreSearch{
					Languages: map[language.ID]hookcfg.LanguageChoice{
						"go": {Mode: hookcfg.ModeOff},
					},
				},
			}}),
			"",
			nil,
		},
		{
			"two languages",
			New(Deps{Env: fakeEnv{
				languages: map[language.ID]bool{language.Go: true, language.Dart: true},
				servers:   map[string]string{"gopls": "nav", "dart": "sdk"},
			}}),
			"",
			[]string{
				"mcp__sdk__lsp", "mcp__sdk__analyze_files",
				"mcp__nav__go_search", "mcp__nav__go_symbol_references",
			},
		},
		{
			"subagents opted out",
			New(Deps{Env: fakeEnv{
				languages: map[language.ID]bool{language.Go: true},
				servers:   map[string]string{"gopls": "nav"},
				cfg:       hookcfg.PreSearch{Subagents: new(false)},
			}}),
			"",
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := testCase.steer.Present()
			slices.Sort(got)
			want := slices.Clone(testCase.want)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("Present() = %v, want %v", got, testCase.want)
			}
		})
	}
}
