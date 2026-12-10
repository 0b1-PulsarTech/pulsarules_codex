package deps

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Plan struct {
	Index     *knowledge.Index
	Selected  []string
	Installed []string
	Languages []string
	Subagents []string
	Asked     []string
	Hooks     bool
}

func Preloads(idx *knowledge.Index, subagents []string) []string {
	var ids []string
	for _, name := range subagents {
		if agent, ok := idx.Subagent(name); ok {
			ids = append(ids, agent.PreloadSkills...)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func Warnings(plan Plan) []string {
	have := slices.Concat(plan.Selected, plan.Installed)
	var out []string
	if len(plan.Asked) > 0 {
		out = append(out, mentionWarnings(plan, have)...)
	}
	if plan.Hooks {
		out = append(out, hookWarnings(plan, have)...)
	}
	for _, name := range plan.Subagents {
		agent, ok := plan.Index.Subagent(name)
		if !ok {
			continue
		}
		for _, id := range agent.PreloadSkills {
			if !slices.Contains(have, id) {
				out = append(out, fmt.Sprintf(
					"subagent %s preloads %s, which is not installed", name, id))
			}
		}
	}
	return out
}

func mentionWarnings(plan Plan, have []string) []string {
	var out []string
	for _, id := range plan.Asked {
		for _, other := range Mentions(plan.Index, id) {
			if !slices.Contains(have, other) {
				out = append(out, fmt.Sprintf(
					"skill %s mentions %s, which is not installed", id, other))
			}
		}
	}
	return out
}

func hookWarnings(plan Plan, have []string) []string {
	var out []string
	if !slices.Contains(have, knowledge.RouterSkillID) {
		out = append(out, fmt.Sprintf(
			"hooks need skill %s, which is not installed", knowledge.RouterSkillID))
	}
	var gated []string
	for _, skill := range plan.Index.SkillsOrdered() {
		if !skill.LoadBefore.IsEmpty() && !slices.Contains(have, skill.ID) &&
			fitsLanguages(skill, plan.Languages) {
			gated = append(gated, skill.ID)
		}
	}
	if len(gated) > 0 {
		out = append(out, fmt.Sprintf(
			"skill gates are inactive for %s: those skills are not installed",
			strings.Join(gated, ", ")))
	}
	return out
}

func fitsLanguages(skill knowledge.Skill, languages []string) bool {
	return len(skill.Languages) == 0 || len(languages) == 0 ||
		slices.ContainsFunc(skill.Languages, func(own string) bool {
			return slices.Contains(languages, own)
		})
}
