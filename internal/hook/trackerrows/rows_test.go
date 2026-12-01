package trackerrows

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type fakeInput struct {
	prompt string
	tool   string
	held   bool
}

func (fakeInput) Agent() string { return "" }

func fakeSpec(sync hookcfg.TrackerSync, dir string) Spec[fakeInput] {
	return Spec[fakeInput]{
		Server: "tracker", Sync: sync, Dir: dir,
		Prompt: func(in fakeInput) string { return in.prompt },
		Tool:   func(in fakeInput) string { return in.tool },
		Held:   func(in fakeInput) bool { return in.held },
		Texts: templates.New(fstest.MapFS{
			"hooks/tracker-sync.txt.tmpl": {Data: []byte(
				"sync{{if .Project}} for {{.Project}}{{end}}" +
					"{{if .Message}}\nmessage line{{end}}\n")},
			"hooks/tracker-ask.txt":  {Data: []byte("ask line\n")},
			"hooks/tracker-stop.txt": {Data: []byte("stop line\n")},
		}),
	}
}

func rowByID(t *testing.T, rows []trigger.Row[fakeInput], id string) trigger.Row[fakeInput] {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("no row %q", id)
	return trigger.Row[fakeInput]{}
}

func TestRows_Wiring(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		id    string
		event string
		mode  string
		tools string
	}{
		{"tracker-sync-message", "UserPromptSubmit", "user-prompt", ""},
		{"tracker-sync", "UserPromptSubmit", "user-prompt", ""},
		{"tracker-sync-start", "SessionStart", "session-start", ""},
		{"tracker-ask", "PreToolUse", "pre-ask", "AskUserQuestion"},
		{"tracker-stop", "Stop", "stop", ""},
	}
	rows := Rows(fakeSpec(hookcfg.TrackerSync{}, "/work/acme"))
	if len(rows) != len(testCases) {
		t.Fatalf("rows = %d, want %d", len(rows), len(testCases))
	}
	for _, testCase := range testCases {
		t.Run(testCase.id, func(t *testing.T) {
			t.Parallel()
			row := rowByID(t, rows, testCase.id)
			if row.Event != testCase.event || row.Mode != testCase.mode ||
				row.Tools.Claude != testCase.tools || row.Tools.Codex != "" {
				t.Errorf("row = %s/%s/%q, want %s/%s/%q", row.Event, row.Mode, row.Tools.Claude,
					testCase.event, testCase.mode, testCase.tools)
			}
			if row.Requires.MCPName != "tracker" {
				t.Errorf("MCPName = %q, want tracker", row.Requires.MCPName)
			}
		})
	}
}

func TestRows_SyncMatch(t *testing.T) {
	t.Parallel()

	const tagged = "  <cross-session-message from=\"acme-web\">shipped</cross-session-message>"
	const mention = "what does the `<cross-session-message>` tag mean?"
	testCases := []struct {
		name        string
		sync        hookcfg.TrackerSync
		prompt      string
		wantMessage bool
		wantWindow  bool
	}{
		{"plain prompt", hookcfg.TrackerSync{}, "fix the bug", false, true},
		{"empty prompt", hookcfg.TrackerSync{}, "", false, true},
		{"tagged prompt", hookcfg.TrackerSync{}, tagged, true, false},
		{"tag on a later line", hookcfg.TrackerSync{}, "see below\n" + tagged, true, false},
		{"tag mentioned in backticks", hookcfg.TrackerSync{}, mention, false, true},
		{"tag mid-line", hookcfg.TrackerSync{}, "look <cross-session-message> done", false, true},
		{"mode off, plain", hookcfg.TrackerSync{Mode: hookcfg.ModeOff}, "hi", false, false},
		{"mode off, tagged", hookcfg.TrackerSync{Mode: hookcfg.ModeOff}, tagged, false, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rows := Rows(fakeSpec(testCase.sync, "/work/acme"))
			in := fakeInput{prompt: testCase.prompt}
			if got := rowByID(
				t,
				rows,
				"tracker-sync-message",
			).Match(in); got != testCase.wantMessage {
				t.Errorf("message row match = %v, want %v", got, testCase.wantMessage)
			}
			if got := rowByID(t, rows, "tracker-sync").Match(in); got != testCase.wantWindow {
				t.Errorf("window row match = %v, want %v", got, testCase.wantWindow)
			}
		})
	}
}

func TestRows_SyncFrequency(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		sync hookcfg.TrackerSync
		want time.Duration
	}{
		{"default interval", hookcfg.TrackerSync{}, 30 * time.Minute},
		{"configured interval", hookcfg.TrackerSync{IntervalMinutes: new(7)}, 7 * time.Minute},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			row := rowByID(t, Rows(fakeSpec(testCase.sync, "/work/acme")), "tracker-sync")
			if row.Frequency != trigger.OncePerWindow || row.Window != testCase.want {
				t.Errorf("frequency/window = %v/%v, want window %v",
					row.Frequency, row.Window, testCase.want)
			}
		})
	}
	message := rowByID(
		t,
		Rows(fakeSpec(hookcfg.TrackerSync{}, "/work/acme")),
		"tracker-sync-message",
	)
	if message.Frequency != trigger.EveryCall {
		t.Errorf("message row frequency = %v, want every call", message.Frequency)
	}
}

func TestRows_SyncText(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		id   string
		sync hookcfg.TrackerSync
		dir  string
		want string
	}{
		{
			"window, repo name", "tracker-sync",
			hookcfg.TrackerSync{},
			"/work/acme-web", "sync for acme-web",
		},
		{
			"window, configured key", "tracker-sync",
			hookcfg.TrackerSync{Project: "acme"},
			"/work/other", "sync for acme",
		},
		{
			"window, unusable repo name", "tracker-sync",
			hookcfg.TrackerSync{},
			"/work/a b", "sync",
		},
		{"window, no dir", "tracker-sync", hookcfg.TrackerSync{}, "", "sync"},
		{
			"message adds the link line", "tracker-sync-message",
			hookcfg.TrackerSync{},
			"/work/acme", "sync for acme\nmessage line",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			row := rowByID(t, Rows(fakeSpec(testCase.sync, testCase.dir)), testCase.id)
			got, err := row.Produce(fakeInput{})
			if err != nil {
				t.Fatalf("Produce: %v", err)
			}
			if got.Text != testCase.want {
				t.Errorf("text = %q, want %q", got.Text, testCase.want)
			}
		})
	}
}

func TestRows_ProjectFromMainRepository(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		sync      hookcfg.TrackerSync
		commonDir string
		commonErr error
		want      string
	}{
		{
			"worktree names the main repository",
			hookcfg.TrackerSync{},
			"/work/acme-web/.git",
			nil,
			"sync for acme-web",
		},
		{"plain checkout", hookcfg.TrackerSync{}, "/work/wt/.git", nil, "sync for wt"},
		{
			"configured key still wins",
			hookcfg.TrackerSync{Project: "acme"},
			"/work/acme-web/.git",
			nil,
			"sync for acme",
		},
		{
			"git failure falls back to the directory",
			hookcfg.TrackerSync{},
			"",
			errors.New("no git"),
			"sync for wt",
		},
		{
			"common dir not named .git falls back",
			hookcfg.TrackerSync{},
			"/opt/acme-web.git",
			nil,
			"sync for wt",
		},
		{"unusable main repository name", hookcfg.TrackerSync{}, "/work/a b/.git", nil, "sync"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := fakeSpec(testCase.sync, "/work/wt")
			spec.CommonDir = func(string) (string, error) { return testCase.commonDir, testCase.commonErr }
			got, err := rowByID(t, Rows(spec), "tracker-sync").Produce(fakeInput{})
			if err != nil {
				t.Fatalf("Produce: %v", err)
			}
			if got.Text != testCase.want {
				t.Errorf("text = %q, want %q", got.Text, testCase.want)
			}
		})
	}
}

func TestRows_SyncRowsShareTheWindow(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		sync hookcfg.TrackerSync
		want time.Duration
	}{
		{"default interval", hookcfg.TrackerSync{}, 30 * time.Minute},
		{"configured interval", hookcfg.TrackerSync{IntervalMinutes: new(7)}, 7 * time.Minute},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rows := Rows(fakeSpec(testCase.sync, "/work/acme"))
			prompt := rowByID(t, rows, "tracker-sync")
			start := rowByID(t, rows, "tracker-sync-start")
			if prompt.Group != "tracker-sync" || start.Group != prompt.Group {
				t.Errorf("groups = %q/%q, want one shared group", prompt.Group, start.Group)
			}
			type shape struct {
				action trigger.Action
				freq   trigger.Frequency
				window time.Duration
				silent bool
			}
			got := shape{start.Action, start.Frequency, start.Window, start.Produce == nil}
			want := shape{trigger.Mark, trigger.OncePerWindow, testCase.want, true}
			if got != want {
				t.Errorf("start row = %+v, want %+v", got, want)
			}
		})
	}
	off := Rows(fakeSpec(hookcfg.TrackerSync{Mode: hookcfg.ModeOff}, "/work/acme"))
	if rowByID(t, off, "tracker-sync-start").Match(fakeInput{}) {
		t.Error("start row matches while the sync is off")
	}
}

func TestRows_ProduceFailsOnMissingAsset(t *testing.T) {
	t.Parallel()

	spec := fakeSpec(hookcfg.TrackerSync{}, "/work/acme")
	spec.Texts = templates.New(fstest.MapFS{})
	for _, row := range Rows(spec) {
		if row.Produce == nil {
			continue
		}
		t.Run(row.ID, func(t *testing.T) {
			t.Parallel()
			if _, err := row.Produce(fakeInput{}); err == nil {
				t.Error("Produce succeeded without its asset")
			}
		})
	}
}

func TestRows_AskAndStop(t *testing.T) {
	t.Parallel()

	rows := Rows(fakeSpec(hookcfg.TrackerSync{}, "/work/acme"))
	ask := rowByID(t, rows, "tracker-ask")
	stop := rowByID(t, rows, "tracker-stop")

	if ask.Frequency != trigger.OncePerSession || ask.Action != trigger.Context {
		t.Errorf("ask frequency/action = %v/%v, want once per session and context",
			ask.Frequency, ask.Action)
	}
	if !ask.Match(fakeInput{tool: "AskUserQuestion"}) || ask.Match(fakeInput{tool: "Bash"}) {
		t.Error("ask row must match AskUserQuestion only")
	}
	want := trigger.Requires{
		NotDialect: "codex", MCPName: "tracker", TurnHas: "edited", TurnLacks: "tracker-updated",
	}
	if stop.Requires != want || stop.Frequency != trigger.OncePerTurn {
		t.Errorf("stop requires/frequency = %+v/%v", stop.Requires, stop.Frequency)
	}
	if stop.Match(fakeInput{held: true}) || !stop.Match(fakeInput{}) {
		t.Error("stop row must skip a held Stop hook")
	}
}

func TestRows_TextsStayShort(t *testing.T) {
	t.Parallel()

	const maxLines = 2
	for _, row := range Rows(fakeSpec(hookcfg.TrackerSync{}, "/work/acme")) {
		if row.Produce == nil {
			continue
		}
		got, err := row.Produce(fakeInput{})
		if err != nil {
			t.Fatalf("%s: %v", row.ID, err)
		}
		if lines := strings.Count(got.Text, "\n") + 1; lines > maxLines {
			t.Errorf("%s emits %d lines, want at most %d", row.ID, lines, maxLines)
		}
	}
}
