package hook

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

const trackerMCP = `{"mcpServers":{"tracker":{},"nav":{"command":"gopls"}}}`

type trackerFixture struct {
	mcp   string
	hooks hookcfg.Entry
}

func (fx trackerFixture) dispatcher(t *testing.T) (*Dispatcher, *bytes.Buffer, string) {
	t.Helper()
	return fx.dispatcherAt(t, filepath.Join(t.TempDir(), "acme-web"))
}

func (fx trackerFixture) dispatcherAt(
	t *testing.T,
	root string,
) (*Dispatcher, *bytes.Buffer, string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"go.mod":    "module acme\n",
		"main.go":   "package main\n",
		".mcp.json": fx.mcp,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, assets, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	in := projectfacts.InputsFor(root, projectfacts.Env{})
	in.Config = &projectfile.File{Hooks: fx.hooks}
	resolver := projectfacts.New(in)
	disp, out := dispatchCapture(Deps{
		ProjectDir: root, Templates: templates.New(assets),
		Resolver: func() *projectfacts.Resolver { return resolver },
	})
	return disp, out, uniqueSessionID(t)
}

func promptPayload(id, prompt string) []byte {
	return fmt.Appendf(nil, `{"session_id":%q,"prompt":%q}`, id, prompt)
}

func TestTrackerSync_MessageTag(t *testing.T) {
	t.Parallel()

	const messagePrompt = `<cross-session-message from="acme-web">shipped</cross-session-message>`
	disp, out, id := trackerFixture{mcp: trackerMCP}.dispatcher(t)
	for range 2 {
		out.Reset()
		_ = disp.Dispatch("user-prompt", promptPayload(id, messagePrompt))
		text := extractContext(t, out.String())
		for _, want := range []string{
			"get_briefing(since='last') for project acme-web",
			"link it in the tracker in this same turn",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("message prompt output lacks %q:\n%s", want, text)
			}
		}
		if lines := strings.Count(text, "\n") + 1; lines > 2 {
			t.Errorf("injected %d lines, want at most 2:\n%s", lines, text)
		}
	}
}

func TestTrackerSync_Window(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		hooks hookcfg.Entry
		waits []time.Duration
		want  []bool
	}{
		{
			"default thirty minutes",
			hookcfg.Entry{},
			[]time.Duration{time.Minute, 31 * time.Minute},
			[]bool{true, false, true},
		},
		{
			"configured five minutes",
			hookcfg.Entry{TrackerSync: hookcfg.TrackerSync{IntervalMinutes: new(5)}},
			[]time.Duration{time.Minute, 5 * time.Minute},
			[]bool{true, false, true},
		},
		{
			"switched off",
			hookcfg.Entry{TrackerSync: hookcfg.TrackerSync{Mode: hookcfg.ModeOff}},
			[]time.Duration{time.Minute},
			[]bool{false, false},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				disp, out, id := trackerFixture{
					mcp:   trackerMCP,
					hooks: testCase.hooks,
				}.dispatcher(
					t,
				)
				got := []bool{}
				fire := func() {
					out.Reset()
					_ = disp.Dispatch("user-prompt", promptPayload(id, "fix the build"))
					got = append(got, strings.Contains(out.String(), "get_briefing(since='last')"))
				}
				fire()
				for _, wait := range testCase.waits {
					time.Sleep(wait)
					fire()
				}
				if fmt.Sprint(got) != fmt.Sprint(testCase.want) {
					t.Errorf("sync fired = %v, want %v", got, testCase.want)
				}
			})
		})
	}
}

func TestTrackerSync_SessionStartClaimsTheWindow(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		sources []string
		hooks   hookcfg.Entry
	}{
		{"startup", []string{"startup"}, hookcfg.Entry{}},
		{"compact after a synced prompt", []string{"startup", "compact"}, hookcfg.Entry{}},
		{
			"switched off stays silent",
			[]string{"startup"},
			hookcfg.Entry{TrackerSync: hookcfg.TrackerSync{Mode: hookcfg.ModeOff}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out, id := trackerFixture{mcp: trackerMCP, hooks: testCase.hooks}.dispatcher(t)
			for _, source := range testCase.sources {
				_ = disp.Dispatch("session-start", fmt.Appendf(nil,
					`{"session_id":%q,"source":%q}`, id, source))
				out.Reset()
				_ = disp.Dispatch("user-prompt", promptPayload(id, "fix the build"))
			}
			if strings.Contains(out.String(), "get_briefing") {
				t.Errorf("sync line after a session start:\n%s", out.String())
			}
		})
	}
}

func TestTrackerSync_FactsPortCarriesHooks(t *testing.T) {
	t.Parallel()

	fixture := trackerFixture{mcp: trackerMCP, hooks: hookcfg.Entry{
		TrackerSync: hookcfg.TrackerSync{Project: "acme-core"},
	}}
	disp, _, _ := fixture.dispatcher(t)
	if got := disp.facts.Hooks().TrackerSync.Project; got != "acme-core" {
		t.Errorf("facts hooks project = %q, want acme-core", got)
	}
}

func TestTrackerSync_LinkedWorktreeUsesTheMainRepositoryName(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	main := filepath.Join(base, "acme-web")
	if err := os.MkdirAll(main, 0o750); err != nil {
		t.Fatal(err)
	}
	gitInit(t, main)
	for _, args := range [][]string{
		{
			"-c", "user.name=Acme", "-c", "user.email=dev@example.test", "-c", "core.hooksPath=/dev/null",
			"commit", "-q", "--allow-empty", "-m", "init",
		},
		{"worktree", "add", "-q", filepath.Join(base, "wt"), "-b", "probe"},
	} {
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", main}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	disp, out, id := trackerFixture{mcp: trackerMCP}.dispatcherAt(t, filepath.Join(base, "wt"))
	_ = disp.Dispatch("user-prompt", promptPayload(id, "fix the build"))
	if want := "for project acme-web"; !strings.Contains(out.String(), want) {
		t.Errorf("output %q lacks %q", out.String(), want)
	}
}

func TestTrackerSync_ProjectAndGating(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		fixture trackerFixture
		want    string
	}{
		{"repo name is the fallback", trackerFixture{mcp: trackerMCP}, "for project acme-web"},
		{
			"configured key wins",
			trackerFixture{mcp: trackerMCP, hooks: hookcfg.Entry{
				TrackerSync: hookcfg.TrackerSync{Project: "acme-core"},
			}},
			"for project acme-core",
		},
		{"no tracker server stays silent", trackerFixture{mcp: `{"mcpServers":{}}`}, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out, id := testCase.fixture.dispatcher(t)
			_ = disp.Dispatch("user-prompt", promptPayload(id, "hello"))
			if testCase.want == "" && out.Len() != 0 {
				t.Fatalf("wrote %q, want nothing", out.String())
			}
			if !strings.Contains(out.String(), testCase.want) {
				t.Errorf("output %q lacks %q", out.String(), testCase.want)
			}
		})
	}
}

func TestTrackerAsk(t *testing.T) {
	t.Parallel()

	const ask = `{"session_id":%q,"tool_name":"AskUserQuestion","tool_input":{}}`
	testCases := []struct {
		name    string
		fixture trackerFixture
		want    []bool
	}{
		{"once per session", trackerFixture{mcp: trackerMCP}, []bool{true, false}},
		{"no tracker server", trackerFixture{mcp: `{"mcpServers":{}}`}, []bool{false, false}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out, id := testCase.fixture.dispatcher(t)
			for _, want := range testCase.want {
				out.Reset()
				_ = disp.Dispatch("pre-ask", fmt.Appendf(nil, ask, id))
				if got := out.Len() > 0; got != want {
					t.Fatalf("emitted = %v, want %v (%q)", got, want, out.String())
				}
				if want {
					text := extractContext(t, out.String())
					if !strings.Contains(text, "kind=decision") ||
						strings.Contains(out.String(), "deny") {
						t.Errorf("nudge = %q", out.String())
					}
				}
			}
		})
	}
}
