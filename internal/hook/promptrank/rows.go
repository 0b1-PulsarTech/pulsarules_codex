package promptrank

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skillrank"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Facts interface {
	HasLanguage(id language.ID) bool
	SkillInstalled(id string) bool
}

type Spec[Input trigger.Payload] struct {
	Index      *knowledge.Index
	Settings   hookcfg.SkillRank
	Facts      Facts
	Texts      templates.Set
	IsCodex    bool
	IsAntigrav bool
	Prompt     func(Input) string
	Transcript func(Input) string
	Suggested  func(in Input, skill string) bool
	Suggest    func(in Input, skill string)
	Debug      func(msg string, err error)
}

type view struct {
	Codex       bool
	Antigravity bool
	Skills      []string
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	enabled := spec.Settings.Enabled() && spec.Index != nil
	raw := spec.Prompt
	spec.Prompt = func(in Input) string { return OwnerText(raw(in)) }
	return []trigger.Row[Input]{{
		ID: "skill-rank", Event: "UserPromptSubmit", Mode: "user-prompt",
		Match:   func(in Input) bool { return enabled && spec.Prompt(in) != "" },
		Produce: spec.produce,
	}}
}

func (spec Spec[Input]) produce(in Input) (trigger.Emission, error) {
	picks := skillrank.New(spec.Index).Rank(spec.collect(in), skillrank.Options{
		Limit: spec.Settings.Limit(), Languages: spec.languages(),
		Installed: spec.Facts.SkillInstalled,
	})
	fresh := make([]string, 0, len(picks))
	for _, pick := range picks {
		if !spec.Suggested(in, pick.Skill) {
			fresh = append(fresh, pick.Skill)
		}
	}
	if len(fresh) == 0 {
		return trigger.Emission{}, nil
	}
	text, err := spec.Texts.Render(
		"hooks/skill-rank.txt.tmpl",
		view{Codex: spec.IsCodex, Antigravity: spec.IsAntigrav, Skills: fresh},
	)
	if err != nil {
		return trigger.Emission{}, err
	}
	for _, id := range fresh {
		spec.Suggest(in, id)
	}
	return trigger.Emission{Text: text}, nil
}

func (spec Spec[Input]) languages() []string {
	var found []string
	for _, skill := range spec.Index.Skills {
		for _, lang := range skill.Languages {
			if !slices.Contains(found, lang) && spec.Facts.HasLanguage(language.ID(lang)) {
				found = append(found, lang)
			}
		}
	}
	return found
}
