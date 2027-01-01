package validate

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/deps"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/agentcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/clausecheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/familycheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/listingcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate/skillcheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Result struct {
	Errors   []string
	Warnings []string
}

func (result *Result) OK() bool { return len(result.Errors) == 0 }

type Check func(*knowledge.Index) []string

func (result *Result) Warn(idx *knowledge.Index, checks ...Check) {
	for _, step := range checks {
		result.Warnings = append(result.Warnings, step(idx)...)
	}
}

func Validate(idx *knowledge.Index, extra ...Check) Result {
	pipeline := []Check{
		ruleSummaries,
		crossReferences,
		skillCompositions,
		skillBodies,
		clausecheck.Clauses,
		skillSidecars,
		skillNormativeSections,
		profileOverrides,
		routerPresent,
		routerSkillIDs,
		emojiThemeShortcodes,
		nonCanonicalSections,
		patternExamples,
		goCounterparts,
		exampleParses,
		codeShapedRuleExamples,
		familycheck.Families,
		agentcheck.Subagents,
		skillcheck.Roles,
		skillcheck.LoadBefore,
		skillcheck.Digests,
		deps.Dangling,
		listingcheck.Descriptions,
		listingcheck.Hidden,
	}
	var result Result
	for _, step := range pipeline {
		result.Errors = append(result.Errors, step(idx)...)
	}
	// Extra carries checks (registry, evals) injected by the CLI: registry pulls ~200 packages.
	for _, step := range extra {
		result.Errors = append(result.Errors, step(idx)...)
	}
	return result
}
