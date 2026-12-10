package hookcfg

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type WholeRead struct {
	Mode  Mode `yaml:"mode"`
	Lines *int `yaml:"lines"`
}

func (read WholeRead) ModeOrDefault() Mode {
	return cmp.Or(read.Mode, ModeDeny)
}

func (read WholeRead) Threshold() int {
	const standard = 300
	return valueOr(read.Lines, standard)
}

func (read WholeRead) overlaid(over WholeRead) WholeRead {
	return WholeRead{
		Mode:  cmp.Or(over.Mode, read.Mode),
		Lines: cmp.Or(over.Lines, read.Lines),
	}
}

func (read WholeRead) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	const highest = 100000
	checkChoice(problems, field.Key("mode"), "mode", read.Mode, Modes())
	checkRange(problems, field.Key("lines"), read.Lines, highest)
}
