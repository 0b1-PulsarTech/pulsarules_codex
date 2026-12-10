package loopguard

import (
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Spec[Input trigger.Payload] struct {
	Settings hookcfg.LoopGuard
	Texts    templates.Set
	Log      eventlog.Log
	// Failure reads the failed call; a zero Failure means the call is not a failure to count.
	Failure func(Input) Failure
	Session func(Input) string
	// Claim reports true once per turn, so at most one note reaches the model in a turn.
	Claim func(Input) bool
	// Starts reports whether the input opens a turn; Ends whether it closes one.
	Starts func(Input) bool
	Ends   func(Input) bool
}

type view struct {
	Turn    bool
	Label   string
	Count   int
	Elapsed int
	Median  int
	Percent int
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	enabled := func(Input) bool { return spec.Settings.Enabled() }
	return []trigger.Row[Input]{
		{
			ID: "loop-failure", Event: "PostToolUseFailure", Mode: "loop-guard", ClaudeOnly: true,
			Match: func(in Input) bool { return enabled(in) && spec.Failure(in) != Failure{} },
			Produce: func(in Input) (trigger.Emission, error) {
				text, err := spec.failureNote(in)
				return trigger.Emission{Text: text}, err
			},
		},
		spec.turnRow(
			trigger.Row[Input]{
				ID:    "loop-turn-start",
				Event: "UserPromptSubmit",
				Mode:  "user-prompt",
			},
			eventlog.TurnStart,
			spec.Starts,
			spec.turnNote,
		),
		spec.turnRow(
			trigger.Row[Input]{ID: "loop-turn-end", Event: "Stop", Mode: "stop"},
			eventlog.TurnEnd, spec.Ends, silent,
		),
	}
}

func (spec Spec[Input]) turnRow(
	row trigger.Row[Input], reason string, when func(Input) bool, lead func(Input) (string, error),
) trigger.Row[Input] {
	row.Match = func(in Input) bool { return spec.Settings.Enabled() && when(in) }
	row.Produce = func(in Input) (trigger.Emission, error) {
		text, err := lead(in)
		// A log failure must not change what the agent is told.
		_ = spec.Log.Append(spec.Session(in), "", eventlog.Event{
			Kind: eventlog.KindTurn, Reason: reason, At: time.Now().Unix(),
		})
		return trigger.Emission{Text: text}, err
	}
	return row
}

func silent[Input trigger.Payload](Input) (string, error) { return "", nil }

func (spec Spec[Input]) failureNote(in Input) (string, error) {
	fail, session, agent := spec.Failure(in), spec.Session(in), in.Agent()
	key := fail.Fingerprint()
	count := 1
	for _, event := range spec.Log.Read(session, agent) {
		if event.Kind == eventlog.KindFailure && event.Key == key {
			count++
		}
	}
	_ = spec.Log.Append(session, agent, eventlog.Event{
		Kind: eventlog.KindFailure, Tool: fail.Tool, Key: key,
	})
	if count < spec.Settings.Repeats() {
		return spec.turnNote(in)
	}
	reason := eventlog.LoopSilent
	var text string
	if !spec.isNoted(session, agent, key) && spec.Claim(in) {
		reason = eventlog.LoopNote
		var err error
		text, err = spec.Texts.Render(
			"hooks/loop-guard.txt.tmpl",
			view{Label: fail.Label(), Count: count},
		)
		if err != nil {
			return "", err //nolint:wrapcheck // the template set names the asset.
		}
	}
	_ = spec.Log.Append(session, agent, eventlog.Event{
		Kind: eventlog.KindLoop, Tool: fail.Tool, Key: key, Reason: reason, Lines: count,
	})
	return text, nil
}

func (spec Spec[Input]) isNoted(session, agent, key string) bool {
	type noteKey struct{ kind, reason, key string }
	want := noteKey{string(eventlog.KindLoop), eventlog.LoopNote, key}
	for _, event := range spec.Log.Read(session, agent) {
		if (noteKey{string(event.Kind), event.Reason, event.Key}) == want {
			return true
		}
	}
	return false
}

func (spec Spec[Input]) turnNote(in Input) (string, error) {
	if in.Agent() != "" {
		return "", nil
	}
	session := spec.Session(in)
	percent := spec.Settings.TurnPercent()
	elapsed, median, isOver := Overrun(spec.Log.Read(session, ""), time.Now(), percent)
	if !isOver || !spec.Claim(in) {
		return "", nil
	}
	_ = spec.Log.Append(
		session,
		"",
		eventlog.Event{Kind: eventlog.KindLoop, Reason: eventlog.LoopTurn},
	)
	text, err := spec.Texts.Render("hooks/loop-guard.txt.tmpl", view{
		Turn:    true,
		Elapsed: int(elapsed.Minutes()),
		Median:  int(median.Minutes()),
		Percent: percent,
	})
	return text, err //nolint:wrapcheck // the template set names the asset.
}
