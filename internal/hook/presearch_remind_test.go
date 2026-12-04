package hook

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
)

const goSearch = `{"pattern":"NewServer","type":"go"}`

type steerSession struct {
	test    *testing.T
	disp    *Dispatcher
	out     *bytes.Buffer
	session string
}

func newSteerSession(t *testing.T, fixture steerFixture) *steerSession {
	t.Helper()
	disp, out := fixture.dispatcher(t)
	return &steerSession{test: t, disp: disp, out: out, session: uniqueSessionID(t)}
}

func (ss *steerSession) call(agent, tool, input string) string {
	ss.test.Helper()
	payload := steerPayload(ss.session, agent, tool, input)
	ss.out.Reset()
	_ = ss.disp.Dispatch("tool-calls", payload)
	_ = ss.disp.Dispatch("pre-search", payload)
	return ss.out.String()
}

func (ss *steerSession) ageReminders() {
	ss.test.Helper()
	old := time.Now().Add(-time.Hour)
	pattern := filepath.Join(os.TempDir(), marker.RemindPrefix+"*."+ss.session)
	found, err := filepath.Glob(pattern)
	if err != nil || len(found) == 0 {
		ss.test.Fatalf("remind markers for %s = %v, %v", ss.session, found, err)
	}
	for _, path := range found {
		if err = os.Chtimes(path, old, old); err != nil {
			ss.test.Fatal(err)
		}
	}
}

func TestPreSearch_BlocksOnceThenReminds(t *testing.T) {
	t.Parallel()

	ss := newSteerSession(t, steerFixture{files: goProject()})
	steps := []struct {
		name  string
		tool  string
		input string
		want  string
		has   string
	}{
		{"first search is denied", "Grep", goSearch, "deny", "Run this search 2 more times"},
		{"the repeat is denied again", "Grep", goSearch, "deny", "Run this search once more"},
		{"the third attempt is quiet", "Grep", goSearch, "none", ""},
		{"the fourth call reminds", "Grep", goSearch, "context", "mcp__nav__go_search"},
		{"the reminder does not repeat", "Grep", goSearch, "none", ""},
	}
	for _, step := range steps {
		raw := ss.call("", step.tool, step.input)
		assertSteer(
			t,
			steerCase{name: step.name, want: step.want, contains: nonEmpty(step.has)},
			raw,
		)
	}
}

func nonEmpty(text string) []string {
	if text == "" {
		return nil
	}
	return []string{text}
}

func TestPreSearch_RemindsAfterTheSpan(t *testing.T) {
	t.Parallel()

	ss := newSteerSession(t, steerFixture{files: goProject()})
	assertSteer(t, steerCase{want: "deny"}, ss.call("", "Grep", goSearch))
	assertSteer(t, steerCase{want: "deny"}, ss.call("", "Grep", goSearch))
	assertSteer(t, steerCase{want: "none"}, ss.call("", "Grep", goSearch))
	ss.ageReminders()
	assertSteer(t, steerCase{want: "context", contains: []string{"mcp__nav__go_search"}},
		ss.call("", "Grep", goSearch))
}

func TestPreSearch_ConfiguredWindowIsUsed(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: goProject(), hooks: hookcfg.Entry{
		Steering: hookcfg.Steering{RemindAfterCalls: new(1)},
	}}
	ss := newSteerSession(t, fixture)
	assertSteer(t, steerCase{want: "deny", contains: []string{"after 1 calls"}},
		ss.call("", "Grep", goSearch))
	assertSteer(t, steerCase{want: "context"}, ss.call("", "Grep", goSearch))
}

func TestPreSearch_SubagentHasItsOwnWindow(t *testing.T) {
	t.Parallel()

	ss := newSteerSession(t, steerFixture{files: goProject()})
	assertSteer(t, steerCase{want: "deny"}, ss.call("", "Grep", goSearch))
	assertSteer(t, steerCase{want: "deny"}, ss.call("agent-7", "Grep", goSearch))
	assertSteer(t, steerCase{want: "deny"}, ss.call("agent-7", "Grep", goSearch))
	assertSteer(t, steerCase{want: "none"}, ss.call("agent-7", "Grep", goSearch))
}

func TestPreSearch_ConfiguredDenyCountIsUsed(t *testing.T) {
	t.Parallel()

	fixture := steerFixture{files: goProject(), hooks: hookcfg.Entry{
		Steering: hookcfg.Steering{DenyCount: new(3), RemindAfterCalls: new(50)},
	}}
	ss := newSteerSession(t, fixture)
	assertSteer(t, steerCase{want: "deny", contains: []string{"3 more times"}},
		ss.call("", "Grep", goSearch))
	assertSteer(t, steerCase{want: "deny", contains: []string{"2 more times"}},
		ss.call("", "Grep", goSearch))
	assertSteer(t, steerCase{want: "deny", contains: []string{"once more"}},
		ss.call("", "Grep", goSearch))
	assertSteer(t, steerCase{want: "none"}, ss.call("", "Grep", goSearch))
}

func TestPreSearch_LevelsChangeWhatSearchesDo(t *testing.T) {
	t.Parallel()

	testCases := []steerCase{
		{
			name: "misuse only nudges a Go search", want: "context",
			fixture: steerFixture{files: goProject(), hooks: hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelMisuse},
			}},
			contains: []string{"mcp__nav__go_search"}, lacks: []string{"Run this search again"},
		},
		{
			name: "off silences the search", want: "none",
			fixture: steerFixture{files: goProject(), hooks: hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelOff},
			}},
		},
		{
			name: "aggressive denies the search", want: "deny",
			fixture: steerFixture{files: goProject(), hooks: hookcfg.Entry{
				Steering: hookcfg.Steering{Level: hookcfg.LevelAggressive},
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ss := newSteerSession(t, testCase.fixture)
			assertSteer(t, testCase, ss.call("", "Grep", goSearch))
		})
	}
}

func TestPreSearch_PythonSearchGoesThroughAgentLSP(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"pyproject.toml": "[project]\nname = \"acme\"\n",
		"app/main.py":    "def load_config():\n    pass\n",
		".mcp.json":      `{"mcpServers":{"lsp":{"command":"agent-lsp"}}}`,
	}
	ss := newSteerSession(t, steerFixture{files: files})
	raw := ss.call("", "Bash", bashInput("rg 'def load_config' -t py"))
	assertSteer(t, steerCase{
		want: "deny",
		contains: []string{
			`mcp__lsp__find_symbol {"query":"load_config"}`,
			"mcp__lsp__find_references",
		},
		lacks: []string{"mcp__gopls__"},
	}, raw)
}

func TestPreSearch_SvelteSearchGoesThroughReferencesNotSymbolSearch(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"package.json":         "{}\n",
		"svelte.config.js":     "export default {};\n",
		"src/App.svelte":       "<script>let count = 0;</script>\n",
		"src/routes/page.js":   "export const load = () => {};\n",
		".mcp.json":            `{"mcpServers":{"lsp":{"command":"agent-lsp"}}}`,
		"src/lib/Component.js": "export const NewServer = 1;\n",
	}
	ss := newSteerSession(t, steerFixture{files: files, languages: []string{"svelte"}})
	assertSteer(t, steerCase{
		want: "deny",
		contains: []string{
			`mcp__lsp__find_references {"file_path":"<file>","position_pattern":"@@NewServer@@"}`,
		},
		lacks: []string{"find_symbol", "go_to_symbol"},
	}, ss.call("", "Grep", `{"pattern":"NewServer","glob":"*.svelte"}`))
}
