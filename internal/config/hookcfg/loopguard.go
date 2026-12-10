package hookcfg

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type LoopGuard struct {
	Mode Mode `yaml:"mode"`
	Max  *int `yaml:"max_repeats"`
	Turn *int `yaml:"turn_percent"`
}

func LoopGuardModes() []Mode {
	return []Mode{ModeNudge, ModeOff}
}

func (guard LoopGuard) ModeOrDefault() Mode {
	return cmp.Or(guard.Mode, ModeNudge)
}

func (guard LoopGuard) Enabled() bool { return guard.ModeOrDefault() != ModeOff }

func (guard LoopGuard) Repeats() int {
	const standard = 3
	return valueOr(guard.Max, standard)
}

func (guard LoopGuard) TurnPercent() int {
	const standard = 250
	return valueOr(guard.Turn, standard)
}

func (guard LoopGuard) overlaid(over LoopGuard) LoopGuard {
	return LoopGuard{
		Mode: cmp.Or(over.Mode, guard.Mode),
		Max:  cmp.Or(over.Max, guard.Max),
		Turn: cmp.Or(over.Turn, guard.Turn),
	}
}

func (guard LoopGuard) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	const maxRepeats, maxPercent = 20, 10000
	checkChoice(problems, field.Key("mode"), "mode", guard.Mode, LoopGuardModes())
	checkRange(problems, field.Key("max_repeats"), guard.Max, maxRepeats)
	checkRange(problems, field.Key("turn_percent"), guard.Turn, maxPercent)
}
