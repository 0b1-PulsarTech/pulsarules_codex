package steer

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type insideEnv struct{ fakeEnv }

func (insideEnv) Resolve(_, target string) (string, bool) { return target, true }

func TestDecideAndActive_NeedAWiredLanguage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		args   []string
		wantOK bool
	}{
		{"agent-lsp serves python", []string{"python:ty,server"}, true},
		{"agent-lsp serves only typescript", []string{"typescript:tsgo,--lsp,--stdio"}, false},
		{"a hand-written entry with no args", nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			env := fakeEnv{
				languages: map[language.ID]bool{language.Python: true},
				servers:   map[string]string{"agent-lsp": "lsp"},
				lspArgs:   testCase.args,
			}
			steerer := New(Deps{Env: insideEnv{env}})
			_, _, active := steerer.Active(language.Python)
			if active != testCase.wantOK {
				t.Errorf("Active = %v, want %v", active, testCase.wantOK)
			}
			request := searchintent.Request{Tool: "Grep", Pattern: "Handler", Type: "python"}
			_, decided := steerer.Decide(request, "")
			if decided != testCase.wantOK {
				t.Errorf("Decide = %v, want %v", decided, testCase.wantOK)
			}
		})
	}
}

func TestGuide_AHandWrittenAgentLSPEntryWithoutArgs(t *testing.T) {
	t.Parallel()

	env := fakeEnv{
		languages: map[language.ID]bool{language.Python: true},
		servers:   map[string]string{"agent-lsp": "lsp"},
	}
	got, err := guideSteerer(t, env).SessionGuide()
	if err != nil {
		t.Fatal(err)
	}
	assertText(t, got, []string{"- Python:", "mcp__lsp__find_symbol"}, nil)
}

func TestGuide_SelectFollowsTheResolvedAlwaysLoad(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		deferred map[string]bool
		want     []string
		lacks    []string
	}{
		{"pinned always loaded", nil, nil, []string{"ToolSearch", "select:"}},
		{
			"left to deferral by the project",
			map[string]bool{"gopls": true},
			[]string{"mcp__gopls__go_search"},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			env := fakeEnv{
				languages: map[language.ID]bool{language.Go: true},
				servers:   map[string]string{"gopls": "gopls"},
				deferred:  testCase.deferred,
			}
			got, err := guideSteerer(t, env).SessionGuide()
			if err != nil {
				t.Fatal(err)
			}
			assertText(t, got, append([]string{"- Go:"}, testCase.want...), testCase.lacks)
			if len(testCase.want) > 0 && !strings.Contains(got, "select:") {
				t.Errorf("guide lacks a ToolSearch select line:\n%s", got)
			}
		})
	}
}
