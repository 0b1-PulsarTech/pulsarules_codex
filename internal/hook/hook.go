package hook

import (
	"cmp"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
)

func (disp *Dispatcher) Dispatch(mode string, payload []byte) error {
	payloads := decodeHookPayloads(payload, disp.dialect)
	session := newSessionTracker(payloads[0].SessionID)
	start := time.Now()

	disp.outcome = stopOutcome{}
	disp.skillMemo = nil
	err := disp.run(session, mode, payloads)

	disp.flushOutput()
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

func sessionContract(disp *Dispatcher) func(hookPayload) (trigger.Emission, error) {
	return func(hookPayload) (trigger.Emission, error) {
		text, err := contract.Session(disp.templates)
		if err != nil {
			return trigger.Emission{}, fmt.Errorf("session contract: %w", err)
		}
		return trigger.Emission{Text: text}, nil
	}
}

func subagentContract(disp *Dispatcher) func(hookPayload) (trigger.Emission, error) {
	return func(hookPayload) (trigger.Emission, error) {
		text, err := contract.Subagent(disp.templates)
		if err != nil {
			return trigger.Emission{}, fmt.Errorf("subagent contract: %w", err)
		}
		return trigger.Emission{Text: text}, nil
	}
}

func (disp *Dispatcher) subagentSteer(hookPayload) (trigger.Emission, error) {
	text, err := disp.steer.SubagentGuide()
	return trigger.Emission{Text: text}, err
}

func (disp *Dispatcher) sessionSteer(hookPayload) (trigger.Emission, error) {
	text, err := disp.steer.SessionGuide()
	return trigger.Emission{Text: text}, err
}

func (disp *Dispatcher) reviewRows() []hookRow {
	const timeoutSeconds = 90
	edited := func(in hookPayload) bool {
		return in.patchOp.PostEdit() && in.ToolInput.FilePath != ""
	}
	return []hookRow{
		{
			ID: "subagent-stop", Event: "SubagentStop", Mode: "subagent-stop", ClaudeOnly: true,
			Timeout:  timeoutSeconds,
			Requires: trigger.Requires{ProjectDir: true},
			Match:    func(in hookPayload) bool { return !in.StopHookActive },
			Produce:  disp.subagentStopEmission,
		},
		{
			// Claude Code 2.1.271 hands the report back before SubagentStop, so review here too.
			ID: "subagent-handback", Event: "PreToolUse", Mode: "subagent-handback",
			Tools: trigger.Tools{Claude: "SubagentHandback"}, Timeout: timeoutSeconds,
			Requires:  trigger.Requires{ProjectDir: true},
			Frequency: trigger.OncePerContent,
			Key:       func(in hookPayload) string { return in.AgentID },
			Match:     func(in hookPayload) bool { return in.AgentID != "" },
			Produce:   disp.subagentStopEmission,
		},
		{
			ID: "post-edit-analysis", Event: "PostToolUse", Mode: "post-edit",
			Tools:     trigger.Tools{Claude: "Write|Edit|MultiEdit", Codex: codexEditTools},
			Frequency: trigger.OncePerContent, Match: edited,
			Key:     func(in hookPayload) string { return in.ToolInput.FilePath },
			Produce: disp.fileAnalysisEmission,
		},
	}
}

func (disp *Dispatcher) fileAnalysisEmission(in hookPayload) (trigger.Emission, error) {
	const budget = time.Second
	if !disp.facts.Hooks().PostEdit.Enabled() || disp.reviews.File == nil {
		return trigger.Emission{}, nil
	}
	file := in.ToolInput.FilePath
	if !filepath.IsAbs(file) {
		file = filepath.Join(cmp.Or(in.CWD, disp.projectDir), file)
	}
	found, finished := review.Within(budget, func() review.Findings {
		return disp.reviews.File(disp.projectDir, file)
	})
	if !finished {
		return trigger.Emission{}, nil
	}
	return trigger.Emission{Text: found.Text}, nil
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
