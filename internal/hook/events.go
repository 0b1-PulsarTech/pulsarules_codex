package hook

import "slices"

type handler func(
	disp *Dispatcher, session *sessionTracker, in hookPayload, host string,
) (stopOutcome, error)

type plainRun func(*Dispatcher, *sessionTracker, hookPayload, string) error

type Event struct {
	Host    string
	Matcher string
	Mode    string
	// ClaudeOnly marks an event whose trigger exists only on Claude Code (the Skill tool, an MCP server).
	ClaudeOnly bool
	Timeout    int
	handle     handler
}

func plain(run plainRun) handler {
	return func(
		disp *Dispatcher, session *sessionTracker, in hookPayload, host string,
	) (stopOutcome, error) {
		return stopOutcome{}, run(disp, session, in, host)
	}
}

func Events() []Event {
	return slices.Concat(sessionEvents(), toolEvents(), turnEvents())
}

func sessionEvents() []Event {
	return []Event{
		{
			Host:   "SessionStart",
			Mode:   "session-start",
			handle: plain((*Dispatcher).emitSessionStart),
		},
		{Host: "SubagentStart", Mode: "subagent-start", handle: plain(startSubagent)},
		{Host: "SessionEnd", Mode: "session-end", handle: plain(endSession)},
	}
}

func toolEvents() []Event {
	return []Event{
		{
			Host: "PreToolUse", Matcher: "Write|Edit|MultiEdit", Mode: "pre-edit",
			handle: plain((*Dispatcher).emitPreEdit),
		},
		{
			Host: "PreToolUse", Matcher: "Grep|Glob|Bash", Mode: "pre-search",
			handle: plain((*Dispatcher).emitPreSearch),
		},
		{
			Host: "PostToolUse", Matcher: "Write|Edit|MultiEdit", Mode: "post-edit",
			handle: plain((*Dispatcher).emitPostEdit),
		},
		{
			Host: "PostToolUse", Matcher: "Skill", Mode: "post-skill", ClaudeOnly: true,
			handle: plain((*Dispatcher).emitPostSkill),
		},
	}
}

func turnEvents() []Event {
	const stopTimeoutSeconds = 90

	return []Event{
		{Host: "UserPromptSubmit", Mode: "user-prompt", handle: plain(startTurn)},
		// The host default is 600s and it discards output past the timeout; the Stop
		// deadline must stay under this by the margin the host/claude test pins.
		{Host: "Stop", Mode: "stop", Timeout: stopTimeoutSeconds, handle: stopHandler},
	}
}

func startTurn(_ *Dispatcher, session *sessionTracker, _ hookPayload, _ string) error {
	session.ResetTurn()
	return nil
}

func startSubagent(disp *Dispatcher, _ *sessionTracker, _ hookPayload, host string) error {
	return disp.emitSubagentStart(host)
}

func endSession(_ *Dispatcher, session *sessionTracker, _ hookPayload, _ string) error {
	session.Cleanup()
	return nil
}

func stopHandler(
	disp *Dispatcher, session *sessionTracker, in hookPayload, host string,
) (stopOutcome, error) {
	// Both hosts set this when a Stop hook already continued the turn: the documented loop guard.
	if in.StopHookActive {
		return stopOutcome{}, nil
	}
	return disp.emitStop(host, session)
}
