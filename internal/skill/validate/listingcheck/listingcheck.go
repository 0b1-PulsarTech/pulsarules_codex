package listingcheck

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const MaxDescription = 300

func Descriptions(idx *knowledge.Index) []string {
	var problems []string
	over := func(kind, id, description string) {
		if size := utf8.RuneCountInString(description); size > MaxDescription {
			problems = append(problems, fmt.Sprintf(
				"%s %q description is %d characters, over the %d cap", kind, id, size,
				MaxDescription,
			))
		}
	}
	for _, skill := range slices.Concat(idx.Skills, idx.Generated) {
		over("skill", skill.ID, skill.Description)
	}
	for _, agent := range idx.Subagents {
		over("subagent", agent.ID, agent.Description)
	}
	return problems
}

func Hidden(idx *knowledge.Index) []string {
	var problems []string
	for _, skill := range idx.Generated {
		if skill.HideFromModel {
			problems = append(problems, fmt.Sprintf(
				"generated skill %q cannot set hide_from_model", skill.ID,
			))
		}
	}
	for _, skill := range idx.Skills {
		if !skill.HideFromModel {
			continue
		}
		for _, reason := range reasons(idx, skill) {
			problems = append(problems, fmt.Sprintf(
				"skill %q is hidden from the model but %s", skill.ID, reason,
			))
		}
	}
	return problems
}

func reasons(idx *knowledge.Index, skill knowledge.Skill) []string {
	var found []string
	if skill.AlwaysLoad {
		found = append(found, "is always loaded")
	}
	if routerNames(idx.Router, skill.ID) {
		found = append(found, "the router names it")
	}
	if !skill.LoadBefore.IsEmpty() {
		found = append(found, "a load_before gate demands it")
	}
	for _, agent := range idx.Subagents {
		if slices.Contains(agent.Skills(), skill.ID) ||
			(skill.Role != "" && slices.Contains(agent.PreloadRoles, skill.Role)) {
			found = append(found, fmt.Sprintf("subagent %q loads it", agent.ID))
		}
	}
	for _, other := range slices.Concat(idx.Skills, idx.Generated) {
		if slices.Contains(other.ComposeSkills, skill.ID) {
			found = append(found, fmt.Sprintf("skill %q composes it", other.ID))
		}
	}
	return append(found, bodyReasons(idx, skill.ID)...)
}

func bodyReasons(idx *knowledge.Index, id string) []string {
	var found []string
	for _, other := range idx.Skills {
		if other.ID != id && names(idx.Body(knowledge.KindSkill, other.ID), id) {
			found = append(found, fmt.Sprintf("skill %q body names it", other.ID))
		}
	}
	for _, rule := range idx.Rules {
		if names(idx.Body(knowledge.KindRule, rule.ID), id) {
			found = append(found, fmt.Sprintf("rule %q body names it", rule.ID))
		}
	}
	for _, agent := range idx.Subagents {
		if names(idx.Body(knowledge.KindSubagent, agent.ID), id) {
			found = append(found, fmt.Sprintf("subagent %q body names it", agent.ID))
		}
	}
	return found
}

func names(body, id string) bool {
	return strings.Contains(body, "[["+id+"]]") || strings.Contains(body, "[["+id+"#") ||
		strings.Contains(body, "`"+id+"`")
}

func routerNames(spec knowledge.RouterSpec, id string) bool {
	for _, group := range [][]knowledge.RouterBaselineEntry{
		spec.Baseline.Always, spec.Baseline.CommitLast, spec.Baseline.Conditional,
	} {
		if slices.ContainsFunc(group, func(entry knowledge.RouterBaselineEntry) bool {
			return entry.Skill == id
		}) {
			return true
		}
	}
	return slices.ContainsFunc(spec.Dispatch, func(row knowledge.RouterDispatchRow) bool {
		return slices.Contains(row.Skills, id)
	}) || slices.ContainsFunc(spec.Order, func(step knowledge.RouterOrderStep) bool {
		return slices.Contains(step.Skills, id)
	})
}
