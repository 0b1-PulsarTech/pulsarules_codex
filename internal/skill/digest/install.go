package digest

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

// AGENTS.md must stay under the 32 KiB Codex reads by default, and an Antigravity rule file
// holds about 12,000 characters, the contract included.
const FileBudget = 10000

type Selection struct {
	IDs []string
	// First names the project's languages: their sections lead and take the budget first.
	First []string
}

func ForSkills(idx *knowledge.Index, sel Selection, budget int) (string, error) {
	installed := func(id string) bool { return slices.Contains(sel.IDs, id) }
	// A language counts only through a skill of its own; a neutral skill fits them all.
	var first, others []string
	for _, lang := range Languages(idx) {
		if !slices.ContainsFunc(idx.Skills, func(skill knowledge.Skill) bool {
			return len(skill.Digest) > 0 && slices.Contains(skill.Languages, lang) &&
				installed(skill.ID)
		}) {
			continue
		}
		if slices.Contains(sel.First, lang) {
			first = append(first, lang)
		} else {
			others = append(others, lang)
		}
	}
	sections, err := Render(idx, Request{
		Languages: append(first, others...), Installed: installed,
	})
	if err != nil {
		return "", err
	}
	split := slices.IndexFunc(sections, func(section Section) bool {
		return !slices.Contains(sel.First, section.Language)
	})
	if split < 0 {
		split = len(sections)
	}
	lead := Fit(sections[:split], budget).Text
	if lead != "" {
		budget -= len(lead) + len(separator)
	}
	tail := Fit(sections[split:], budget).Text
	if lead == "" || tail == "" {
		return lead + tail, nil
	}
	return lead + separator + tail, nil
}
