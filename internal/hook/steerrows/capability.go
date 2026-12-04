package steerrows

import (
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (spec Spec[Input]) checkRows() []trigger.Row[Input] {
	table := steer.Table()
	rows := make([]trigger.Row[Input], 0, 1+len(table))
	rows = append(rows, trigger.Row[Input]{
		ID: "capability-deny", Event: "PreToolUse", Mode: "tool-calls",
		// The server name is read at run time; an install-time name would miss a renamed server.
		Requires: trigger.Requires{NotDialect: dialect.Codex},
		Action:   trigger.Deny,
		Match: func(in Input) bool {
			text, _ := spec.Steer.CapabilityDenial(spec.Server, spec.Tool(in), spec.File(in))
			return text != ""
		},
		Produce: func(in Input) (trigger.Emission, error) {
			text, err := spec.Steer.CapabilityDenial(spec.Server, spec.Tool(in), spec.File(in))
			return trigger.Emission{Text: text}, err
		},
	})
	for _, row := range table {
		rows = append(rows, spec.diagnosticsRow(language.ID(row.Lang.ID)))
	}
	return rows
}

func (spec Spec[Input]) diagnosticsRow(id language.ID) trigger.Row[Input] {
	return trigger.Row[Input]{
		ID: "post-edit-check-" + string(id), Event: "PostToolUse", Mode: "post-edit",
		Tools: spec.Tools, Requires: trigger.Requires{ProjectDir: true},
		Frequency: trigger.OncePerWindow, Window: spec.Window,
		Match: func(in Input) bool {
			return language.ForExtension(filepath.Ext(spec.Edited(in))).ID == id
		},
		Produce: func(Input) (trigger.Emission, error) {
			text, err := spec.Steer.CheckText(id)
			return trigger.Emission{Text: text}, err
		},
	}
}
