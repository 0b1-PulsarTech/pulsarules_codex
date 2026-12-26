package hookcfg

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type Guards struct {
	EnvRead     Mode `yaml:"env-read"`
	ReadOnlyGit Mode `yaml:"read-only-git"`
	Publish     Mode `yaml:"publish"`
}

func GuardModes() []Mode {
	return []Mode{ModeDeny, ModeOff}
}

func (guards Guards) BlocksEnvRead() bool {
	return cmp.Or(guards.EnvRead, ModeDeny) == ModeDeny
}

func (guards Guards) BlocksReadOnlyGit() bool { return guards.ReadOnlyGit == ModeDeny }

func (guards Guards) BlocksPublish() bool { return guards.Publish == ModeDeny }

func (guards Guards) overlaid(over Guards) Guards {
	return Guards{
		EnvRead:     cmp.Or(over.EnvRead, guards.EnvRead),
		ReadOnlyGit: cmp.Or(over.ReadOnlyGit, guards.ReadOnlyGit),
		Publish:     cmp.Or(over.Publish, guards.Publish),
	}
}

func (guards Guards) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	checkChoice(problems, field.Key("env-read"), "mode", guards.EnvRead, GuardModes())
	checkChoice(problems, field.Key("read-only-git"), "mode", guards.ReadOnlyGit, GuardModes())
	checkChoice(problems, field.Key("publish"), "mode", guards.Publish, GuardModes())
}
