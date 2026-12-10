package skillgate

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

const (
	GateEditID = "skill-gate-edit"
	GateBashID = "skill-gate-bash"
	LoadedID   = "post-skill"
)

type Spec[Input trigger.Payload] struct {
	Gate Gate
	Call func(Input) Call
	// Off is set for hosts with no Skill tool hook, where a deny could never be released.
	Off bool
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	// The rows ride on modes the installed hooks already call, so no reinstall is needed.
	const pre = "PreToolUse"
	ready := trigger.Requires{ProjectDir: true}
	return []trigger.Row[Input]{
		{
			ID: GateEditID, Event: pre, Mode: "pre-edit", Requires: ready,
			Tools: trigger.Tools{Claude: "Write|Edit|MultiEdit"},
			Match: func(in Input) bool {
				return slices.Contains([]string{"Write", "Edit", "MultiEdit"}, spec.Call(in).Tool)
			},
			Produce: spec.gate,
		},
		{
			ID: GateBashID, Event: pre, Mode: "pre-search", Requires: ready,
			Tools:   trigger.Tools{Claude: "Bash"},
			Match:   func(in Input) bool { return spec.Call(in).Tool == "Bash" },
			Produce: spec.gate,
		},
		{
			ID: LoadedID, Event: "PostToolUse", Mode: LoadedID,
			Tools:   trigger.Tools{Claude: skillTool},
			Match:   func(in Input) bool { return spec.Call(in).Tool == skillTool },
			Produce: spec.loaded,
		},
	}
}

func (spec Spec[Input]) gate(in Input) (trigger.Emission, error) {
	if spec.Off {
		return trigger.Emission{}, nil
	}
	call := spec.Call(in)
	need, found := spec.Gate.Needed(call)
	if !found {
		return trigger.Emission{}, nil
	}
	if need.Mode != hookcfg.ModeWarn {
		// A failed log write must not lift the deny, so the emission goes out regardless.
		_ = spec.Gate.Denied(call, need)
		return trigger.Emission{Text: need.Reason, Block: true}, nil
	}
	first, err := spec.Gate.Warned(call, need.Skill)
	if err != nil || !first {
		return trigger.Emission{}, err
	}
	return trigger.Emission{Text: need.Reason}, nil
}

func (spec Spec[Input]) loaded(in Input) (trigger.Emission, error) {
	call := spec.Call(in)
	if spec.Off || call.Skill == "" {
		return trigger.Emission{}, nil
	}
	return trigger.Emission{}, spec.Gate.Loaded(call, call.Skill)
}
