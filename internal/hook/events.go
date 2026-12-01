package hook

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/tracker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trackerrows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type Event struct {
	Host         string
	Matcher      string
	CodexMatcher string
	Mode         string
	// ClaudeOnly marks an event whose trigger exists only on Claude Code (the Skill tool, an MCP server).
	ClaudeOnly bool
	// Tracker marks an event whose Claude matcher names the tracker MCP server.
	Tracker bool
	Timeout int
}

const ModePostTracker = "post-tracker"

type hookRow = trigger.Row[hookPayload]

func Events() []Event {
	wirings := trigger.WiringOf((&Dispatcher{}).rows())
	events := make([]Event, 0, len(wirings))
	for _, wire := range wirings {
		events = append(events, Event{
			Host: wire.Event, Matcher: wire.Claude, CodexMatcher: wire.Codex, Mode: wire.Mode,
			ClaudeOnly: wire.ClaudeOnly, Tracker: wire.Tracker, Timeout: wire.Timeout,
		})
	}
	return events
}

func (disp *Dispatcher) rows() []hookRow {
	return slices.Concat(
		disp.sessionRows(), disp.preEditRows(), disp.searchRows(), disp.postEditRows(),
		disp.toolMarkRows(), disp.turnRows(), disp.trackerRows(), disp.subagentRows(),
	)
}

func (disp *Dispatcher) trackerSync() hookcfg.TrackerSync {
	// Events() builds rows on a zero Dispatcher, which has no facts to read.
	if disp.facts == nil {
		return hookcfg.TrackerSync{}
	}
	return disp.facts.Hooks().TrackerSync
}

func (disp *Dispatcher) trackerRows() []hookRow {
	return trackerrows.Rows(trackerrows.Spec[hookPayload]{
		Server: trackerServer(disp.trackerServer), Sync: disp.trackerSync(), Dir: disp.projectDir,
		CommonDir: vcs.CommonDir,
		Prompt:    func(in hookPayload) string { return in.Prompt },
		Tool:      func(in hookPayload) string { return in.ToolName },
		Held:      func(in hookPayload) bool { return in.StopHookActive },
		Texts:     disp.templates,
	})
}

func (disp *Dispatcher) sessionRows() []hookRow {
	const start, group = "SessionStart", "session-start"
	return []hookRow{
		{
			ID: "no-project-dir", Requires: trigger.Requires{NoProjectDir: true},
			Frequency: trigger.OncePerSession, Action: trigger.Warn, Produce: noProjectDirNotice,
		},
		{
			ID: "session-compact", Event: start, Mode: group, Action: trigger.Cleanup,
			Match: func(in hookPayload) bool { return in.Source == "compact" },
		},
		{
			ID: group, Event: start, Mode: group, Frequency: trigger.OncePerSession,
			Produce: sessionContract(disp),
		},
		{
			ID: "knowledge-drift", Event: start, Mode: group, Group: group,
			Requires:  trigger.Requires{ProjectDir: true},
			Frequency: trigger.OncePerSession, Produce: disp.driftNotice,
		},
		{
			ID: "tracker-start", Event: start, Mode: group, Group: group,
			Requires:  trigger.Requires{MCPName: disp.trackerServer},
			Frequency: trigger.OncePerSession, Produce: disp.asset("hooks/tracker-start.txt"),
		},
		{
			ID: "subagent-start", Event: "SubagentStart", Mode: "subagent-start",
			Produce: subagentContract(disp),
		},
		{
			ID: "subagent-steer", Event: "SubagentStart", Mode: "subagent-start",
			Produce: disp.subagentSteer,
		},
		{ID: "session-end", Event: "SessionEnd", Mode: "session-end", Action: trigger.Cleanup},
	}
}

func (disp *Dispatcher) toolMarkRows() []hookRow {
	const post = "PostToolUse"
	return []hookRow{
		{
			ID:     "post-skill",
			Event:  post,
			Mode:   "post-skill",
			Tools:  trigger.Tools{Claude: "Skill"},
			Action: trigger.Mark,
			Mark:   trigger.Marker{Session: true, Name: "router-loaded"},
			Match:  func(in hookPayload) bool { return isRouterSkill(in.ToolInput.Skill) },
		},
		{
			ID: ModePostTracker, Event: post, Mode: ModePostTracker, Tracker: true,
			Tools:  trigger.Tools{Claude: trackername.Matcher(trackerServer(disp.trackerServer))},
			Action: trigger.Mark, Mark: trigger.Marker{Name: "tracker-updated"},
			Match: func(in hookPayload) bool { return tracker.IsWrite(in.ToolName) },
		},
	}
}

func (disp *Dispatcher) turnRows() []hookRow {
	const stopTimeoutSeconds = 90
	// The host default is 600s and it discards output past the timeout; the Stop
	// deadline must stay under this by the margin the host/claude test pins.
	notHeld := func(in hookPayload) bool { return !in.StopHookActive }
	return []hookRow{
		{
			ID:     "user-prompt",
			Event:  "UserPromptSubmit",
			Mode:   "user-prompt",
			Action: trigger.ResetTurn,
		},
		{
			ID: "stop", Event: "Stop", Mode: "stop", Timeout: stopTimeoutSeconds,
			Requires: trigger.Requires{ProjectDir: true}, Frequency: trigger.OncePerContent,
			Match: notHeld, Produce: disp.stopEmission,
		},
	}
}

func newSteerer(deps Deps, facts factSet) *steer.Steerer {
	return steer.New(steer.Deps{
		Env:       steer.Facts{Root: deps.ProjectDir, Resolver: facts.resolver},
		Codex:     deps.Dialect == dialect.Codex,
		Templates: deps.Templates,
	})
}

func (disp *Dispatcher) searchRows() []hookRow {
	const event = "PreToolUse"
	tools := trigger.Tools{Claude: "Grep|Glob|Bash", Codex: "Bash"}
	rows := []hookRow{{
		ID: "pre-search-deny", Event: event, Mode: "pre-search", Tools: tools,
		Requires:  trigger.Requires{ProjectDir: true},
		Frequency: trigger.OncePerContent, Action: trigger.Deny,
		Match: disp.steersDeny, Key: disp.steerKey, Produce: disp.denyText,
	}}
	// One nudge row per language gives each its own once-only marker.
	for _, steered := range steer.Table() {
		rows = append(rows, hookRow{
			ID: "pre-search-nudge-" + steered.Lang.ID, Event: event, Mode: "pre-search",
			Tools: tools, Requires: trigger.Requires{ProjectDir: true},
			Frequency: trigger.FromConfig(disp.steer.Frequency()),
			Match:     disp.steersNudge(steered.Lang.ID), Produce: disp.nudgeText,
		})
	}
	return append(rows, hookRow{
		ID: "commit-seen", Event: event, Mode: "pre-search",
		Tools:  trigger.Tools{Claude: "Bash", Codex: "Bash"},
		Action: trigger.Mark, Mark: trigger.Marker{Name: "edited"},
		Match: func(in hookPayload) bool { return tracker.IsCommit(in.ToolInput.Command) },
	})
}
