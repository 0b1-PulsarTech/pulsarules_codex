package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func rowProject(t *testing.T) (dir, skillsDir string) {
	t.Helper()

	dir, skillsDir = t.TempDir(), t.TempDir()
	vcstest.Init(t, dir)
	files := map[string]string{
		"go.mod": "module x\n", "dirty.go": "package x\n",
		".mcp.json": `{"mcpServers":{"nav":{"command":"gopls"}}}`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	installSkillFixture(t, skillsDir, "gopls-navigation")
	return dir, skillsDir
}

func TestEvents_EveryRowDispatches(t *testing.T) {
	t.Parallel()

	seenModes := map[string]bool{}
	idx := preEditIndex(t)
	for _, event := range Events() {
		t.Run(event.Mode, func(t *testing.T) {
			t.Parallel()

			if event.Host == "" || event.Mode == "" {
				t.Fatalf("incomplete event row: %+v", event)
			}
			dir, skillsDir := rowProject(t)
			id := uniqueSessionID(t)
			disp, out := dispatchCapture(Deps{
				Index: idx, ProjectDir: dir, SkillsDir: skillsDir,
				Governance: stubGovernance("\nGovernance checks:\n  - stub\n", 1),
			})
			session := newSessionTracker(id)
			session.OncePerSession("probe")
			payload := fmt.Appendf(nil,
				`{"session_id":%q,"tool_name":"Bash","tool_input":`+
					`{"file_path":"dirty.go","command":"rg NewServer -t go"}}`, id)

			if err := disp.Dispatch(event.Mode, payload); err != nil {
				t.Fatalf("Dispatch(%q): %v", event.Mode, err)
			}
			assertRowOutput(t, event, session, out.Bytes())
		})
		if seenModes[event.Mode] {
			t.Errorf("mode %q appears twice in the table", event.Mode)
		}
		seenModes[event.Mode] = true
	}
}

func assertRowOutput(t *testing.T, event Event, session *sessionTracker, output []byte) {
	t.Helper()

	silentModes := map[string]bool{
		"user-prompt": true, "post-skill": true, "post-tracker": true, "pre-ask": true,
		"subagent-stop": true, "subagent-handback": true, "tool-calls": true,
		"refs-mark": true, "loop-guard": true,
	}
	switch {
	case event.Mode == "session-end":
		if !session.OncePerSession("probe") {
			t.Error("session-end left the session markers in place")
		}
	case silentModes[event.Mode]:
		if len(output) != 0 {
			t.Errorf("mode %q wrote %q, want nothing", event.Mode, output)
		}
	default:
		var emitted hookOutput
		if err := json.Unmarshal(output, &emitted); err != nil {
			t.Fatalf("mode %q emitted no hook output: %v (%q)", event.Mode, err, output)
		}
		if got := emitted.HookSpecificOutput.HookEventName; got != event.Host {
			t.Errorf("hookEventName = %q, want the row host %q", got, event.Host)
		}
	}
}

func TestEvents_StopTimeoutOutlastsGovernance(t *testing.T) {
	t.Parallel()

	const minimumMargin = 15 * time.Second
	for _, event := range Events() {
		if event.Mode != "stop" {
			continue
		}
		hostTimeout := time.Duration(event.Timeout) * time.Second
		if hostTimeout < stopGovernanceDeadline+minimumMargin {
			t.Errorf("Stop timeout %s must exceed the governance deadline %s by %s",
				hostTimeout, stopGovernanceDeadline, minimumMargin)
		}
	}
}

func TestEvents_UnknownModeIsSilent(t *testing.T) {
	t.Parallel()

	disp, out := dispatchCapture(Deps{ProjectDir: t.TempDir()})
	if err := disp.Dispatch("no-such-mode", newSessionPayload(t)); err != nil {
		t.Fatalf("Dispatch must never block, got %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("unknown mode wrote %q, want nothing", out.String())
	}
}

func TestDispatchUserPrompt_StartsANewTurn(t *testing.T) {
	t.Parallel()

	id := uniqueSessionID(t)
	session := newSessionTracker(id)
	session.MarkTurn("edited")
	session.MarkSession("router-loaded")
	disp, out := dispatchCapture(Deps{})

	_ = disp.Dispatch("user-prompt", fmt.Appendf(nil, `{"session_id":%q}`, id))

	if out.Len() != 0 {
		t.Errorf("user-prompt wrote %q, want nothing", out.String())
	}
	if session.TurnHas("edited") {
		t.Error("user-prompt left the previous turn's marker")
	}
	if !session.SessionHas("router-loaded") {
		t.Error("user-prompt cleared a session marker")
	}
}

func trackerConfig(t *testing.T, servers string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), ".mcp.json")
	if err := os.WriteFile(path, []byte(`{"mcpServers":{`+servers+`}}`), 0o600); err != nil {
		t.Fatalf("write mcp config: %v", err)
	}
	return path
}

type trackerStep struct {
	mode   string
	fields string
}

func runSteps(disp *Dispatcher, out interface{ Reset() }, id string, steps []trackerStep) {
	for _, step := range steps {
		out.Reset()
		_ = disp.Dispatch(step.mode, fmt.Appendf(nil, `{"session_id":%q,%s}`, id, step.fields))
	}
}

type trackerStopCase struct {
	name    string
	servers string
	dialect string
	steps   []trackerStep
	want    bool
}

func trackerStopCases() []trackerStopCase {
	return slices.Concat(trackerSignalCases(), trackerTurnCases())
}

func trackerSignalCases() []trackerStopCase {
	const (
		edit     = `"tool_input":{"file_path":"a.go"}`
		commit   = `"tool_name":"Bash","tool_input":{"command":"git add -A && git commit -m x"}`
		noCommit = `"tool_name":"Bash","tool_input":{"command":"git status"}`
		stop     = `"stop_hook_active":false`
	)
	return []trackerStopCase{
		{
			"edit without tracker update asks",
			`"tracker":{}`,
			"",
			[]trackerStep{{"post-edit", edit}, {"stop", stop}},
			true,
		},
		{"no edit stays silent", `"tracker":{}`, "", []trackerStep{{"stop", stop}}, false},
		{"update_issue satisfies it", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit},
			{"post-tracker", `"tool_name":"mcp__tracker__update_issue"`},
			{"stop", stop},
		}, false},
		{"add_comment satisfies it", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit},
			{"post-tracker", `"tool_name":"mcp__tracker__add_comment"`},
			{"stop", stop},
		}, false},
		{"create_issue satisfies it", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit},
			{"post-tracker", `"tool_name":"mcp__tracker__create_issue"`},
			{"stop", stop},
		}, false},
		{"link_issues satisfies it", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit},
			{"post-tracker", `"tool_name":"mcp__tracker__link_issues"`},
			{"stop", stop},
		}, false},
		{"create_decision is no tool of the tracker", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit},
			{"post-tracker", `"tool_name":"mcp__tracker__create_decision"`},
			{"stop", stop},
		}, true},
		{"a read-only tracker call does not", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit},
			{"post-tracker", `"tool_name":"mcp__tracker__get_briefing"`},
			{"stop", stop},
		}, true},
		{
			"a commit counts as an edit",
			`"tracker":{}`,
			"",
			[]trackerStep{{"pre-search", commit}, {"stop", stop}},
			true,
		},
		{
			"another shell command does not",
			`"tracker":{}`,
			"",
			[]trackerStep{{"pre-search", noCommit}, {"stop", stop}},
			false,
		},
	}
}

func trackerTurnCases() []trackerStopCase {
	const (
		edit = `"tool_input":{"file_path":"a.go"}`
		stop = `"stop_hook_active":false`
	)
	return []trackerStopCase{
		{"asks once per turn", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit}, {"stop", stop}, {"stop", stop},
		}, false},
		{
			"a new turn re-arms it",
			`"tracker":{}`,
			"",
			[]trackerStep{
				{
					"post-edit",
					edit,
				},
				{"stop", stop},
				{"user-prompt", `"cwd":"."`},
				{"post-edit", edit},
				{"stop", stop},
			},
			true,
		},
		{"a new turn forgets the earlier edit", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit}, {"user-prompt", `"cwd":"."`}, {"stop", stop},
		}, false},
		{"stop hook already active", `"tracker":{}`, "", []trackerStep{
			{"post-edit", edit}, {"stop", `"stop_hook_active":true`},
		}, false},
		{
			"tracker not configured",
			`"gopls":{}`,
			"",
			[]trackerStep{{"post-edit", edit}, {"stop", stop}},
			false,
		},
		{"codex never gets a blocking reminder", `"tracker":{}`, dialect.Codex, []trackerStep{
			{"post-edit", edit}, {"stop", stop},
		}, false},
	}
}

func TestLificStop(t *testing.T) {
	t.Parallel()

	testCases := trackerStopCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out := dispatchCapture(Deps{
				ProjectDir: t.TempDir(), MCPConfig: trackerConfig(t, testCase.servers),
				Dialect: testCase.dialect,
			})
			runSteps(disp, out, uniqueSessionID(t), testCase.steps)
			if got := strings.Contains(out.String(), "tracker stop text"); got != testCase.want {
				t.Errorf(
					"tracker stop reminder = %v, want %v (output %q)",
					got,
					testCase.want,
					out.String(),
				)
			}
		})
	}
}

func TestLificStop_CombinesWithGovernance(t *testing.T) {
	t.Parallel()

	dir, skillsDir := rowProject(t)
	disp, out := dispatchCapture(Deps{
		ProjectDir: dir, SkillsDir: skillsDir, MCPConfig: trackerConfig(t, `"tracker":{}`),
		Governance: stubGovernance("\nGovernance checks:\n  - stub\n", 1),
	})
	runSteps(disp, out, uniqueSessionID(t), []trackerStep{
		{"post-edit", `"tool_input":{"file_path":"dirty.go"}`},
		{"stop", `"stop_hook_active":false`},
	})

	text := extractContext(t, out.String())
	for _, want := range []string{"Governance checks", "tracker stop text"} {
		if !strings.Contains(text, want) {
			t.Errorf("stop output lacks %q:\n%s", want, text)
		}
	}
}

func TestEmitSessionStart_CustomTrackerServer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		servers string
		server  string
		want    bool
	}{
		{"custom name configured", `"acme-tracker":{}`, "acme-tracker", true},
		{"default name is not the custom one", `"tracker":{}`, "acme-tracker", false},
		{"unset server keeps the default", `"tracker":{}`, "", true},
		{"invalid server falls back to the default", `"tracker":{}`, "a b", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out := dispatchCapture(Deps{
				ProjectDir: t.TempDir(), MCPConfig: trackerConfig(t, testCase.servers),
				TrackerServer: testCase.server,
			})
			_ = disp.Dispatch("session-start", fmt.Appendf(nil,
				`{"session_id":%q,"source":"startup"}`, uniqueSessionID(t)))
			if got := strings.Contains(out.String(), "tracker start text"); got != testCase.want {
				t.Errorf("tracker start = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestEvents_TrackerMatcherDefault(t *testing.T) {
	t.Parallel()

	for _, event := range Events() {
		if event.Mode == ModePostTracker && event.Matcher != "mcp__tracker__.*" {
			t.Errorf("default matcher = %q, want mcp__tracker__.*", event.Matcher)
		}
	}
}

func TestEvents_WiringComesFromTheRows(t *testing.T) {
	t.Parallel()

	const edit, codexEdit = "Write|Edit|MultiEdit", "^(apply_patch|Edit|Write|MultiEdit)$"
	want := []Event{
		{Host: "SessionStart", Mode: "session-start"},
		{Host: "SubagentStart", Mode: "subagent-start"},
		{Host: "SessionEnd", Mode: "session-end"},
		{Host: "PreToolUse", Mode: "pre-edit", Matcher: edit, CodexMatcher: codexEdit},
		{
			Host:         "PreToolUse",
			Mode:         "pre-search",
			Matcher:      "Grep|Glob|Bash|Read",
			CodexMatcher: "Bash",
		},
		{Host: "PreToolUse", Mode: "tool-calls", Matcher: ".*", CodexMatcher: ".*"},
		{
			Host: "PostToolUse", Mode: "refs-mark", ClaudeOnly: true,
			Matcher: "mcp__.*__(go_symbol_references|find_references|find_callers|callers|" +
				"blast_radius|explore_symbol)",
		},
		{Host: "PostToolUse", Mode: "post-edit", Matcher: edit, CodexMatcher: codexEdit},
		{Host: "PostToolUse", Mode: "post-skill", Matcher: "Skill", ClaudeOnly: true},
		{
			Host: "PostToolUse", Mode: ModePostTracker, Matcher: "mcp__tracker__.*",
			ClaudeOnly: true, Tracker: true,
		},
		{Host: "UserPromptSubmit", Mode: "user-prompt"},
		{Host: "Stop", Mode: "stop", Timeout: 90},
		{Host: "PreToolUse", Mode: "pre-ask", Matcher: "AskUserQuestion", ClaudeOnly: true},
		{Host: "SubagentStop", Mode: "subagent-stop", ClaudeOnly: true, Timeout: 90},
		{
			Host: "PreToolUse", Mode: "subagent-handback", Matcher: "SubagentHandback",
			ClaudeOnly: true, Timeout: 90,
		},
		{Host: "PostToolUseFailure", Mode: "loop-guard", ClaudeOnly: true},
	}

	got := Events()

	if !slices.Equal(got, want) {
		t.Errorf("Events() =\n%+v\nwant\n%+v", got, want)
	}
}
