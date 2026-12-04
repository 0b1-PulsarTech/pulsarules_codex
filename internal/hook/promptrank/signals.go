package promptrank

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/transcript"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skillrank"
)

func (spec Spec[Input]) collect(in Input) skillrank.Signals {
	gathered := skillrank.Signals{Prompt: spec.Prompt(in)}
	path := spec.Transcript(in)
	if path == "" {
		return gathered
	}
	// An unreadable transcript degrades to prompt-only ranking.
	tail, err := transcript.Read(path, spec.Settings.TurnWindow())
	if err != nil {
		spec.Debug("skill-rank transcript unreadable", err)
		return gathered
	}
	for _, turn := range tail.Turns {
		gathered.Turns = append(gathered.Turns, turn.Text)
	}
	gathered.Tools, gathered.Files = tail.Tools, tail.Exts
	if spec.Settings.UsesThinking() {
		gathered.Thinking = strings.Join(tail.Thinking, "\n")
	}
	return gathered
}
