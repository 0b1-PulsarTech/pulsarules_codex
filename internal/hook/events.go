package hook

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/profile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/quietstop"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steerrows"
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
	if disp.profile == profile.Coordinator {
		return disp.coordinatorRows()
	}
	return slices.Concat(
		disp.sessionRows(), disp.digestRows(), disp.preEditRows(), disp.searchRows(),
		disp.postEditRows(), disp.gateRows(), disp.toolMarkRows(), disp.turnRows(),
		disp.promptRows(), disp.trackerRows(), disp.reviewRows(), disp.readRows(),
		disp.loopRows(), disp.guardRows(),
	)
}

func (disp *Dispatcher) trackerSync() hookcfg.TrackerSync {
	// Events() builds rows on a zero Dispatcher, which has no facts to read.
	if disp.facts == nil {
		return hookcfg.TrackerSync{}
	}
	return disp.facts.Hooks().TrackerSync
}

func (disp *Dispatcher) searchRows() []hookRow {
	steering := disp.steering()
	return steerrows.Rows(steerrows.Spec[hookPayload]{
		Steer: disp.steer, Window: steering.Span(), Calls: steering.Calls(),
		Denies: steering.Denies(),
		Server: disp.lspServer(),
		Tools:  trigger.Tools{Claude: "Write|Edit|MultiEdit", Codex: codexEditTools},
		Search: hookPayload.searchRequest, Edit: hookPayload.editRequest,
		Tool: func(in hookPayload) string { return in.ToolName },
		File: hookPayload.filePath, Edited: hookPayload.editedPath,
		IsCommit: func(in hookPayload) bool { return tracker.IsCommit(in.ToolInput.Command) },
		Steered:  disp.steeredTo, Followed: disp.followedDeny, Record: disp.recordFollowed,
	})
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
			ID: "event-log-prune", Event: start, Mode: group,
			Frequency: trigger.OncePerSession, Produce: disp.pruneEventLogs,
		},
		{
			ID: "session-compact", Event: start, Mode: group, Action: trigger.Compact,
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
			ID: "session-steer", Event: start, Mode: group, Group: group,
			Requires:  trigger.Requires{ProjectDir: true},
			Frequency: trigger.OncePerSession, Produce: disp.sessionSteer,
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
	notHeld := func(in hookPayload) bool {
		return !in.StopHookActive && !quietstop.Yields(in.TranscriptPath, in.LastAssistantMessage)
	}
	return []hookRow{
		{
			ID:     "user-prompt",
			Event:  "UserPromptSubmit",
			Mode:   "user-prompt",
			Action: trigger.ResetTurn,
			Match:  startsNewTurn,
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
