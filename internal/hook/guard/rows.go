package guard

import (
	"encoding/json"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/shellcmd"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Spec[Input trigger.Payload] struct {
	Settings hookcfg.Guards
	Texts    templates.Set
	Tool     func(Input) string
	Input    func(Input) []byte
	// IsReadOnly reports whether the calling agent is one that cannot edit files.
	IsReadOnly func(Input) bool
	// PinsModel reports whether the agent type names a model in its own definition.
	PinsModel func(agentType string) bool
}

type call struct {
	Tool         string `json:"-"`
	FilePath     string `json:"file_path"`
	Path         string `json:"path"`
	Glob         string `json:"glob"`
	OutputMode   string `json:"output_mode"`
	Command      string `json:"command"`
	SubagentType string `json:"subagent_type"`
	Model        string `json:"model"`
}

func (made call) commands() []shellcmd.Command {
	return shellcmd.WithInputs(shellcmd.Commands(made.Command))
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	const event, mode = "PreToolUse", "pre-search"
	shell := trigger.Tools{Claude: "Bash", Codex: "Bash"}
	return []trigger.Row[Input]{
		{
			ID: "env-read", Event: event, Mode: mode,
			Tools:  trigger.Tools{Claude: "Read|Grep|Bash", Codex: "Bash"},
			Action: trigger.Deny,
			Match: func(in Input) bool {
				return spec.Settings.BlocksEnvRead() && spec.call(in).readsEnvFile()
			},
			Produce: spec.text("hooks/guard-env-read.txt"),
		},
		{
			ID: "read-only-git", Event: event, Mode: mode, Tools: shell, Action: trigger.Deny,
			Match: func(in Input) bool {
				return spec.Settings.BlocksReadOnlyGit() && spec.call(in).changesGitState() &&
					spec.IsReadOnly(in)
			},
			Produce: spec.text("hooks/guard-read-only-git.txt"),
		},
		{
			ID: "publish", Event: event, Mode: mode, Tools: shell, Action: trigger.Deny,
			Match: func(in Input) bool {
				return spec.Settings.BlocksPublish() && spec.call(in).publishes()
			},
			Produce: spec.text("hooks/guard-publish.txt"),
		},
		{
			// This mode already runs on every tool, so the guard needs no matcher of its own.
			ID: "subagent-model", Event: event, Mode: "tool-calls", Action: trigger.Deny,
			Match: func(in Input) bool {
				return spec.Settings.BlocksSubagentModel() &&
					spec.call(in).leavesModelOpen(spec.PinsModel)
			},
			Produce: spec.text("hooks/guard-subagent-model.txt"),
		},
	}
}

func (spec Spec[Input]) call(in Input) call {
	var made call
	// A malformed input degrades to an empty call, which no guard matches.
	_ = json.Unmarshal(spec.Input(in), &made)
	made.Tool = spec.Tool(in)
	return made
}

func (spec Spec[Input]) text(name string) func(Input) (trigger.Emission, error) {
	return func(Input) (trigger.Emission, error) {
		text, err := spec.Texts.Text(name)
		return trigger.Emission{Text: text}, err
	}
}
