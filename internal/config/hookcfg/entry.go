package hookcfg

import (
	"cmp"
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Mode string

type Frequency string

const (
	ModeDeny  Mode = "deny"
	ModeNudge Mode = "nudge"
	ModeOff   Mode = "off"

	FrequencyEveryCall      Frequency = "every-call"
	FrequencyOncePerSession Frequency = "once-per-session"
	FrequencyOncePerAgent   Frequency = "once-per-agent"
	FrequencyOncePerTurn    Frequency = "once-per-turn"
)

func defaultModes() map[language.ID]Mode {
	modes := map[language.ID]Mode{}
	for _, id := range mcpserver.Languages() {
		modes[id] = ModeDeny
	}
	modes[language.Dart] = ModeNudge
	return modes
}

type Entry struct {
	PreSearch    PreSearch    `yaml:"pre-search"`
	TrackerSync  TrackerSync  `yaml:"tracker-sync"`
	SubagentStop SubagentStop `yaml:"subagent-stop"`
	PostEdit     PostEdit     `yaml:"post-edit-analysis"`
	Steering     Steering     `yaml:"steering"`
	SkillRank    SkillRank    `yaml:"skill-rank"`
	SkillGate    SkillGate    `yaml:"skill-gate"`
	WholeRead    WholeRead    `yaml:"whole-read"`
	LoopGuard    LoopGuard    `yaml:"loop-guard"`
	Guards       Guards       `yaml:"guards"`
}

type PreSearch struct {
	Mode      Mode                           `yaml:"mode"`
	Frequency Frequency                      `yaml:"frequency"`
	Subagents *bool                          `yaml:"subagents"`
	Languages map[language.ID]LanguageChoice `yaml:"languages"`
	level     Level                          `yaml:"-"`
}

type LanguageChoice struct {
	Mode Mode `yaml:"mode"`
}

func Modes() []Mode {
	return []Mode{ModeDeny, ModeNudge, ModeOff}
}

func Frequencies() []Frequency {
	return []Frequency{
		FrequencyEveryCall, FrequencyOncePerSession, FrequencyOncePerAgent, FrequencyOncePerTurn,
	}
}

func Steered() []language.ID {
	return slices.Sorted(maps.Keys(defaultModes()))
}

func (entry PreSearch) ModeFor(lang language.ID) Mode {
	standard, steered := defaultModes()[lang]
	if !steered {
		return ModeOff
	}
	if mode := entry.Languages[lang].Mode; mode != "" {
		return mode
	}
	return cmp.Or(entry.Mode, entry.levelMode(), standard)
}

func (entry PreSearch) FrequencyOrDefault() Frequency {
	return cmp.Or(entry.Frequency, FrequencyOncePerAgent)
}

func (entry PreSearch) SteersSubagents() bool {
	return entry.Subagents == nil || *entry.Subagents
}

func (entry Entry) Overlaid(private Entry) Entry {
	base, over := entry.PreSearch, private.PreSearch
	langs := maps.Clone(base.Languages)
	if langs == nil && len(over.Languages) > 0 {
		langs = map[language.ID]LanguageChoice{}
	}
	for lang, chosen := range over.Languages {
		langs[lang] = LanguageChoice{Mode: cmp.Or(chosen.Mode, langs[lang].Mode)}
	}
	return Entry{
		PreSearch: PreSearch{
			Mode:      cmp.Or(over.Mode, base.Mode),
			Frequency: cmp.Or(over.Frequency, base.Frequency),
			Subagents: cmp.Or(over.Subagents, base.Subagents),
			Languages: langs,
		},
		TrackerSync:  entry.TrackerSync.overlaid(private.TrackerSync),
		SubagentStop: entry.SubagentStop.overlaid(private.SubagentStop),
		PostEdit:     entry.PostEdit.overlaid(private.PostEdit),
		Steering:     entry.Steering.overlaid(private.Steering),
		SkillRank:    entry.SkillRank.overlaid(private.SkillRank),
		SkillGate:    entry.SkillGate.overlaid(private.SkillGate),
		WholeRead:    entry.WholeRead.overlaid(private.WholeRead),
		LoopGuard:    entry.LoopGuard.overlaid(private.LoopGuard),
		Guards:       entry.Guards.overlaid(private.Guards),
	}
}
