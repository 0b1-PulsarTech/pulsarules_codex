package guard

import (
	"encoding/json"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Spec[Input trigger.Payload] struct {
	Settings hookcfg.Guards
	Texts    templates.Set
	Tool     func(Input) string
	Input    func(Input) []byte
}

type call struct {
	Tool       string `json:"-"`
	FilePath   string `json:"file_path"`
	Path       string `json:"path"`
	Glob       string `json:"glob"`
	OutputMode string `json:"output_mode"`
	Command    string `json:"command"`
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	return []trigger.Row[Input]{{
		ID: "env-read", Event: "PreToolUse", Mode: "pre-search",
		Tools:  trigger.Tools{Claude: "Read|Grep|Bash", Codex: "Bash"},
		Action: trigger.Deny,
		Match: func(in Input) bool {
			return spec.Settings.BlocksEnvRead() && spec.call(in).readsEnvFile()
		},
		Produce: spec.text("hooks/guard-env-read.txt"),
	}}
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
