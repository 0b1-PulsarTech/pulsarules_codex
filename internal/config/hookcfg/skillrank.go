package hookcfg

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type SkillRank struct {
	Mode      Mode  `yaml:"mode"`
	TopK      *int  `yaml:"top_k"`
	TailTurns *int  `yaml:"tail_turns"`
	Thinking  *bool `yaml:"thinking"`
}

func (rank SkillRank) Enabled() bool { return rank.Mode != ModeOff }

func (rank SkillRank) Limit() int {
	const standard = 3
	return valueOr(rank.TopK, standard)
}

func (rank SkillRank) TurnWindow() int {
	const standard = 6
	return valueOr(rank.TailTurns, standard)
}

func (rank SkillRank) UsesThinking() bool {
	return rank.Thinking == nil || *rank.Thinking
}

func (rank SkillRank) overlaid(over SkillRank) SkillRank {
	return SkillRank{
		Mode:      cmp.Or(over.Mode, rank.Mode),
		TopK:      cmp.Or(over.TopK, rank.TopK),
		TailTurns: cmp.Or(over.TailTurns, rank.TailTurns),
		Thinking:  cmp.Or(over.Thinking, rank.Thinking),
	}
}

func (rank SkillRank) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	const maxTopK, maxTurns = 5, 40
	checkChoice(problems, field.Key("mode"), "mode", rank.Mode, SyncModes())
	checkRange(problems, field.Key("top_k"), rank.TopK, maxTopK)
	checkRange(problems, field.Key("tail_turns"), rank.TailTurns, maxTurns)
}
