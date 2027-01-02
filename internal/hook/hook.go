package hook

import (
	"cmp"
	"log/slog"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/quietstop"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/readnote"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (disp *Dispatcher) Dispatch(mode string, payload []byte) error {
	payloads := decodeHookPayloads(payload, disp.dialect)
	session := newSessionTracker(payloads[0].SessionID)
	start := time.Now()

	disp.outcome = stopOutcome{}
	disp.skillMemo = nil
	disp.ledger = review.Ledger{}
	err := disp.run(session, mode, payloads)

	sent := ""
	if disp.flushOutput() {
		sent = disp.output.Delivered()
	}
	disp.ledger.Settle(sent)
	disp.record(session, dispatchRecord{mode: mode, start: start, outcome: disp.outcome, err: err})
	// A hook must never block: a handler failure surfaces only through the log.
	return nil
}

func (disp *Dispatcher) run(session *sessionTracker, mode string, payloads []hookPayload) error {
	engine := trigger.Engine[hookPayload]{
		Rows:    disp.rows(),
		Facts:   disp.facts,
		Markers: session,
		Sink:    hookSink{disp: disp},
		Env:     trigger.Env{ProjectDir: disp.projectDir, Dialect: disp.dialect},
	}
	return engine.Run(mode, payloads)
}

func (disp *Dispatcher) asset(name string) func(hookPayload) (trigger.Emission, error) {
	return func(hookPayload) (trigger.Emission, error) {
		text, err := disp.templates.Text(name)
		return trigger.Emission{Text: text}, err
	}
}

func (disp *Dispatcher) reviewRows() []hookRow {
	const timeoutSeconds = 90
	editRows := disp.editReviewRows()
	rows := make([]hookRow, 0, 2+len(editRows))
	rows = append(rows, hookRow{
		ID: "subagent-stop", Event: "SubagentStop", Mode: "subagent-stop", ClaudeOnly: true,
		Timeout:  timeoutSeconds,
		Requires: trigger.Requires{ProjectDir: true},
		Match:    func(in hookPayload) bool { return !in.StopHookActive },
		Produce:  disp.subagentStopEmission,
	})
	rows = append(rows, hookRow{
		// Claude Code 2.1.271 hands the report back before SubagentStop, so review here too.
		ID: "subagent-handback", Event: "PreToolUse", Mode: "subagent-handback",
		Tools: trigger.Tools{Claude: "SubagentHandback"}, Timeout: timeoutSeconds,
		Requires:  trigger.Requires{ProjectDir: true},
		Frequency: trigger.OncePerContent,
		Key:       func(in hookPayload) string { return in.AgentID },
		Match:     func(in hookPayload) bool { return in.AgentID != "" },
		Produce:   disp.subagentStopEmission,
	})
	return append(rows, editRows...)
}

func (disp *Dispatcher) subagentStopEmission(in hookPayload) (trigger.Emission, error) {
	const budget = 60 * time.Second
	mode := disp.facts.Hooks().SubagentStop.ModeOrDefault()
	if mode == hookcfg.ModeOff || disp.reviews.Subagent == nil {
		return trigger.Emission{}, nil
	}
	dir := cmp.Or(in.CWD, disp.projectDir)
	found, finished := review.Within(budget, func() review.Findings {
		return disp.reviews.Subagent(dir, disp.projectDir)
	})
	if !finished || found.Text == "" {
		return trigger.Emission{}, nil
	}
	disp.outcome = stopOutcome{findings: found.Total}
	block := mode == hookcfg.ModeDeny && found.Errors > 0
	return trigger.Emission{Text: found.Text, Block: block}, nil
}

type stopOutcome struct {
	findings   int
	timedOut   bool
	isFollowed bool
}

type dispatchRecord struct {
	mode    string
	start   time.Time
	outcome stopOutcome
	err     error
}

func (disp *Dispatcher) record(session *sessionTracker, entry dispatchRecord) {
	args := []any{
		slog.String("event", entry.mode),
		slog.String("session_id", session.SessionID()),
		slog.Int64("duration_ms", time.Since(entry.start).Milliseconds()),
		slog.Int("findings", entry.outcome.findings),
		slog.Bool("ok", entry.err == nil),
	}
	if entry.outcome.timedOut {
		args = append(args, slog.Bool("timed_out", true))
	}
	if entry.outcome.isFollowed {
		args = append(args, slog.String("outcome", "followed"))
	}
	if entry.err != nil {
		args = append(args, slog.String("error", entry.err.Error()))
	}
	disp.logger.Info("hook dispatched", args...)
}

func (disp *Dispatcher) steering() hookcfg.Steering {
	// Events() builds rows on a zero Dispatcher, which has no facts to read.
	if disp.facts == nil {
		return hookcfg.Steering{}
	}
	return disp.facts.Hooks().Steering
}

func (disp *Dispatcher) lspServer() string {
	const standard = "agent-lsp"
	if disp.facts == nil {
		return standard
	}
	name, _ := disp.facts.MCPName(standard)
	return cmp.Or(name, standard)
}

func (disp *Dispatcher) wholeRead() hookcfg.WholeRead {
	if disp.facts == nil {
		return hookcfg.WholeRead{}
	}
	return disp.facts.Hooks().WholeRead
}

func (disp *Dispatcher) readRows() []hookRow {
	return readnote.Rows(readnote.Spec[hookPayload]{
		Settings: disp.wholeRead(), Texts: disp.templates,
		IsCodex: disp.dialect == dialect.Codex,
		Server:  disp.goplsServer(),
		Log:     eventlog.Log{Dir: disp.skillGate().Store.Dir},
		Request: hookPayload.readRequest,
		Session: func(in hookPayload) string { return newSessionTracker(in.SessionID).SessionID() },
	})
}

func (disp *Dispatcher) goplsServer() string {
	if disp.facts == nil {
		return ""
	}
	managed, _ := mcpserver.ServerFor(language.Go)
	name, _ := disp.facts.MCPName(managed.Command)
	return name
}

func (in hookPayload) quietTurn() quietstop.Turn {
	return quietstop.Turn{
		Transcript: in.TranscriptPath, Prompt: in.Prompt, Reply: in.LastAssistantMessage,
	}
}
