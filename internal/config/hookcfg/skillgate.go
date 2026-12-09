package hookcfg

import (
	"cmp"
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

const ModeWarn Mode = "warn"

type SkillGate struct {
	Mode   Mode                   `yaml:"mode"`
	Lines  *int                   `yaml:"lines"`
	Skills map[string]SkillChoice `yaml:"skills"`
}

type SkillChoice struct {
	Mode Mode `yaml:"mode"`
}

func GateModes() []Mode {
	return []Mode{ModeDeny, ModeWarn, ModeOff}
}

func (gate SkillGate) ModeFor(skill string) Mode {
	return cmp.Or(gate.Skills[skill].Mode, gate.Mode, ModeDeny)
}

func (gate SkillGate) LinesOrDefault() int {
	const defaultLines = 150
	if gate.Lines == nil {
		return defaultLines
	}
	return *gate.Lines
}

func (gate SkillGate) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	const maxLines = 100_000
	checkChoice(problems, field.Key("mode"), "mode", gate.Mode, GateModes())
	for _, skill := range slices.Sorted(maps.Keys(gate.Skills)) {
		checkChoice(problems, field.Key("skills").Key(skill).Key("mode"), "mode",
			gate.Skills[skill].Mode, GateModes())
	}
	if lines := gate.Lines; lines != nil && (*lines < 1 || *lines > maxLines) {
		problems.Report(field.Key("lines"), "%d is out of range (want 1..%d)", *lines, maxLines)
	}
}

func (gate SkillGate) overlaid(over SkillGate) SkillGate {
	skills := maps.Clone(gate.Skills)
	if skills == nil && len(over.Skills) > 0 {
		skills = map[string]SkillChoice{}
	}
	maps.Copy(skills, over.Skills)
	return SkillGate{
		Mode: cmp.Or(over.Mode, gate.Mode), Lines: cmp.Or(over.Lines, gate.Lines), Skills: skills,
	}
}
