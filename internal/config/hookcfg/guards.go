package hookcfg

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type Guards struct {
	EnvRead Mode `yaml:"env-read"`
}

func GuardModes() []Mode {
	return []Mode{ModeDeny, ModeOff}
}

func (guards Guards) BlocksEnvRead() bool {
	return cmp.Or(guards.EnvRead, ModeDeny) == ModeDeny
}

func (guards Guards) overlaid(over Guards) Guards {
	return Guards{EnvRead: cmp.Or(over.EnvRead, guards.EnvRead)}
}

func (guards Guards) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	checkChoice(problems, field.Key("env-read"), "mode", guards.EnvRead, GuardModes())
}
