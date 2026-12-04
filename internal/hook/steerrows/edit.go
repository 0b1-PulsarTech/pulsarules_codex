package steerrows

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/editintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/steer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

func (spec Spec[Input]) editRows() []trigger.Row[Input] {
	const refsMarked = "refs-looked-up"
	refsTools := []string{
		"go_symbol_references", "find_references", "find_callers", "callers", "blast_radius",
		"explore_symbol",
	}
	return []trigger.Row[Input]{
		spec.editRow("edit-rename", editintent.Rename, trigger.Requires{ProjectDir: true}),
		spec.editRow("edit-signature", editintent.Signature,
			trigger.Requires{ProjectDir: true, SessionLacks: refsMarked}),
		{
			ID: "refs-mark", Event: "PostToolUse", Mode: "refs-mark", ClaudeOnly: true,
			Tools:  trigger.Tools{Claude: "mcp__.*__(" + strings.Join(refsTools, "|") + ")"},
			Action: trigger.Mark, Mark: trigger.Marker{Session: true, Name: refsMarked},
			Match: func(in Input) bool { return isRefsTool(refsTools, spec.Tool(in)) },
		},
	}
}

func isRefsTool(refsTools []string, tool string) bool {
	rest, isMCP := strings.CutPrefix(tool, "mcp__")
	_, name, hasServer := strings.Cut(rest, "__")
	return isMCP && hasServer && slices.Contains(refsTools, name)
}

func (spec Spec[Input]) find(in Input, kind editintent.Kind) (steer.EditNotice, bool) {
	for _, found := range spec.Steer.Edits(spec.Edit(in)) {
		if found.Change.Kind == kind {
			return found, true
		}
	}
	return steer.EditNotice{}, false
}

func (spec Spec[Input]) editRow(
	id string, kind editintent.Kind, requires trigger.Requires,
) trigger.Row[Input] {
	return trigger.Row[Input]{
		ID: id, Event: "PreToolUse", Mode: "pre-edit", Tools: spec.Tools, Requires: requires,
		Frequency: trigger.BlockThenRemind, Action: trigger.Deny,
		Match: func(in Input) bool {
			_, hit := spec.find(in, kind)
			return hit
		},
		Key: func(in Input) string {
			hit, _ := spec.find(in, kind)
			return string(kind) + "|" + hit.Row.Lang.ID
		},
		Produce: spec.editText(kind, (*steer.Steerer).EditText),
		Remind:  spec.editText(kind, (*steer.Steerer).EditRemind),
	}
}

func (spec Spec[Input]) editText(
	kind editintent.Kind, render func(*steer.Steerer, steer.EditNotice) (string, error),
) func(Input) (trigger.Emission, error) {
	return func(in Input) (trigger.Emission, error) {
		hit, found := spec.find(in, kind)
		if !found {
			return trigger.Emission{}, nil
		}
		text, err := render(spec.Steer, hit)
		return trigger.Emission{Text: text}, err
	}
}
