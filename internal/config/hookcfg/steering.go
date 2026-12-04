package hookcfg

import (
	"cmp"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

type Level string

const (
	LevelAggressive Level = "aggressive"
	LevelMisuse     Level = "misuse"
	LevelOff        Level = "off"
)

type Steering struct {
	Level              Level `yaml:"level"`
	RemindAfterCalls   *int  `yaml:"remind_after_calls"`
	RemindAfterMinutes *int  `yaml:"remind_after_minutes"`
	DenyCount          *int  `yaml:"deny_count"`
}

func Levels() []Level {
	return []Level{LevelAggressive, LevelMisuse, LevelOff}
}

func (steering Steering) Calls() int {
	const standard = 3
	return valueOr(steering.RemindAfterCalls, standard)
}

func (steering Steering) Denies() int {
	const standard = 2
	return valueOr(steering.DenyCount, standard)
}

func (steering Steering) Span() time.Duration {
	const standard = 5
	return time.Duration(valueOr(steering.RemindAfterMinutes, standard)) * time.Minute
}

func valueOr(value *int, standard int) int {
	if value == nil {
		return standard
	}
	return *value
}

func (steering Steering) overlaid(private Steering) Steering {
	return Steering{
		Level:              cmp.Or(private.Level, steering.Level),
		RemindAfterCalls:   cmp.Or(private.RemindAfterCalls, steering.RemindAfterCalls),
		RemindAfterMinutes: cmp.Or(private.RemindAfterMinutes, steering.RemindAfterMinutes),
		DenyCount:          cmp.Or(private.DenyCount, steering.DenyCount),
	}
}

func (steering Steering) check(field *strictyaml.Field, problems *strictyaml.Problems) {
	const maxCalls, maxMinutes, maxDenies = 50, 120, 10
	checkChoice(problems, field.Key("level"), "level", steering.Level, Levels())
	checkRange(problems, field.Key("remind_after_calls"), steering.RemindAfterCalls, maxCalls)
	checkRange(problems, field.Key("remind_after_minutes"), steering.RemindAfterMinutes, maxMinutes)
	checkRange(problems, field.Key("deny_count"), steering.DenyCount, maxDenies)
}

func checkRange(problems *strictyaml.Problems, field *strictyaml.Field, value *int, highest int) {
	if value != nil && (*value < 1 || *value > highest) {
		problems.Report(field, "%d is out of range (want 1..%d)", *value, highest)
	}
}

func (entry PreSearch) WithLevel(level Level) PreSearch {
	entry.level = level
	return entry
}

func (entry PreSearch) levelMode() Mode {
	switch entry.level {
	case LevelOff:
		return ModeOff
	case LevelAggressive:
		return ModeDeny
	case LevelMisuse:
		return ModeNudge
	default:
		return ""
	}
}

func (entry Entry) Search() PreSearch {
	return entry.PreSearch.WithLevel(entry.Steering.Level)
}
