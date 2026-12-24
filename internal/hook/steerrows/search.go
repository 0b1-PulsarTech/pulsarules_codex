package steerrows

import (
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

type Spec[Input trigger.Payload] struct {
	Steer    *steer.Steerer
	Window   time.Duration
	Calls    int
	Denies   int
	Server   string
	Tools    trigger.Tools
	Search   func(Input) searchintent.Request
	Edit     func(Input) steer.EditRequest
	Tool     func(Input) string
	File     func(Input) string
	Edited   func(Input) string
	IsCommit func(Input) bool
	Steered  func(Input)
	Followed func(Input) bool
	Record   func(Input)
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	return slices.Concat(spec.searchRows(), spec.counterRows(), spec.editRows(), spec.checkRows())
}

func (spec Spec[Input]) followedRow() trigger.Row[Input] {
	return trigger.Row[Input]{
		ID: "search-followed", Event: "PreToolUse", Mode: "tool-calls",
		Requires: trigger.Requires{NotDialect: dialect.Codex},
		Match:    spec.Followed,
		Produce: func(in Input) (trigger.Emission, error) {
			spec.Record(in)
			return trigger.Emission{}, nil
		},
	}
}

func (spec Spec[Input]) counterRows() []trigger.Row[Input] {
	return []trigger.Row[Input]{
		{
			ID: "commit-seen", Event: "PreToolUse", Mode: "pre-search",
			Tools:  trigger.Tools{Claude: "Bash", Codex: "Bash"},
			Action: trigger.Mark, Mark: trigger.Marker{Name: "edited"}, Match: spec.IsCommit,
		},
		{
			ID: "tool-calls", Event: "PreToolUse", Mode: "tool-calls",
			Tools:  trigger.Tools{Claude: ".*", Codex: ".*"},
			Action: trigger.Count,
		},
		spec.followedRow(),
	}
}

func (spec Spec[Input]) searchRows() []trigger.Row[Input] {
	const event = "PreToolUse"
	tools := trigger.Tools{Claude: "Grep|Glob|Bash", Codex: "Bash"}
	table := steer.Table()
	rows := make([]trigger.Row[Input], 0, 1+len(table))
	rows = append(rows, spec.denyRow(tools))
	// One nudge row per language gives each its own once-only marker.
	for _, steered := range table {
		lang := steered.Lang.ID
		rows = append(rows, trigger.Row[Input]{
			ID: "pre-search-nudge-" + lang, Event: event, Mode: "pre-search",
			Tools: tools, Requires: trigger.Requires{ProjectDir: true},
			Frequency: trigger.FromConfig(spec.Steer.Frequency()),
			Match: func(in Input) bool {
				dec, ok := spec.decide(in)
				return ok && !dec.Deny && dec.Row.Lang.ID == lang
			},
			Produce: spec.text((*steer.Steerer).Nudge),
		})
	}
	return rows
}

func (spec Spec[Input]) decide(in Input) (steer.Decision, bool) {
	return spec.Steer.Decide(spec.Search(in), in.Agent())
}

func (spec Spec[Input]) text(
	render func(*steer.Steerer, steer.Decision) (string, error),
) func(Input) (trigger.Emission, error) {
	return func(in Input) (trigger.Emission, error) {
		dec, ok := spec.decide(in)
		if !ok {
			return trigger.Emission{}, nil
		}
		rendered, err := render(spec.Steer, dec)
		return trigger.Emission{Text: rendered}, err
	}
}

func (spec Spec[Input]) denial(in Input, repeats int) (trigger.Emission, error) {
	return spec.text(func(st *steer.Steerer, dec steer.Decision) (string, error) {
		return st.Deny(dec, repeats)
	})(in)
}

func (spec Spec[Input]) denyRow(tools trigger.Tools) trigger.Row[Input] {
	return trigger.Row[Input]{
		ID: "pre-search-deny", Event: "PreToolUse", Mode: "pre-search", Tools: tools,
		Requires:  trigger.Requires{ProjectDir: true},
		Frequency: trigger.BlockThenRemind, Action: trigger.Deny,
		Window: spec.Window, Calls: spec.Calls, Denies: spec.Denies,
		Match: func(in Input) bool {
			dec, ok := spec.decide(in)
			return ok && dec.Deny
		},
		Key: func(in Input) string {
			dec, _ := spec.decide(in)
			return "search|" + dec.Row.Lang.ID
		},
		Produce: func(in Input) (trigger.Emission, error) { return spec.denial(in, 1) },
		Denial:  spec.denial,
		Remind:  spec.text((*steer.Steerer).Remind),
		Denied:  spec.Steered,
	}
}
