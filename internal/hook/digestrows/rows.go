package digestrows

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/digest"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Spec[Input trigger.Payload] struct {
	Index     *knowledge.Index
	Facts     trigger.Facts
	Languages []language.ID
	// Skip is set for hosts that read the digest from AGENTS.md or an always-on rule.
	Skip bool
	// Match tells such a host apart by its input when the dialect does not.
	Match func(Input) bool
	File  func(Input) string
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	produce := func(Input) (trigger.Emission, error) {
		text, err := spec.text()
		return trigger.Emission{Text: text}, err
	}
	return []trigger.Row[Input]{
		{
			ID: "session-digest", Event: "SessionStart", Mode: "session-start",
			Group: "session-start", Requires: trigger.Requires{ProjectDir: true},
			Frequency: trigger.OncePerSession, Match: spec.Match, Produce: produce,
		},
		{
			ID: "subagent-digest", Event: "SubagentStart", Mode: "subagent-start",
			Requires: trigger.Requires{ProjectDir: true}, Match: spec.Match, Produce: produce,
		},
	}
}

func (spec Spec[Input]) text() (string, error) {
	if spec.Skip {
		return "", nil
	}
	fitted, _, err := spec.fit()
	return fitted.Text, err
}

func (spec Spec[Input]) fit() (digest.Fitted, []digest.Section, error) {
	// The hook string caps at 10,000 characters; the contract and tool guide share it.
	const budget = 7000
	if spec.Index == nil || spec.Facts == nil {
		return digest.Fitted{}, nil, nil
	}
	var langs []string
	for _, id := range spec.Languages {
		if spec.Facts.HasLanguage(id) {
			langs = append(langs, string(id))
		}
	}
	sections, err := digest.Render(spec.Index, digest.Request{
		Languages: langs, Installed: spec.Facts.SkillInstalled,
	})
	if err != nil {
		return digest.Fitted{}, nil, fmt.Errorf("render digest: %w", err)
	}
	return digest.Fit(sections, budget), sections, nil
}
