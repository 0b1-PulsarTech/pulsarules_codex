package agentcheck

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const kib = 1024

func RenderCheck(rnd *render.Renderer) func(*knowledge.Index) []string {
	return func(idx *knowledge.Index) []string {
		problems := make([]string, 0, len(idx.Subagents))
		for _, agent := range idx.Subagents {
			if len(agentEnums(agent)) == 0 {
				problems = append(problems, renderProblems(rnd, idx, agent)...)
			}
			problems = append(problems, preloadProblems(rnd, idx, agent)...)
		}
		return problems
	}
}

func renderProblems(rnd *render.Renderer, idx *knowledge.Index, agent knowledge.Subagent) []string {
	body, err := rnd.RenderSubagent(idx, agent)
	if err != nil {
		return []string{fmt.Sprintf("subagent %q does not render: %v", agent.ID, err)}
	}
	const maxRenderedFile = 24 * kib

	var problems []string
	for _, host := range subagent.Hosts() {
		file, renderErr := subagent.Render(host, agent, body)
		if renderErr != nil {
			problems = append(problems, fmt.Sprintf(
				"subagent %q does not render for %s: %v", agent.ID, host, renderErr,
			))
			continue
		}
		if len(file.Body) > maxRenderedFile {
			problems = append(problems, fmt.Sprintf(
				"subagent %q renders %d bytes for %s, over the %d KiB cap",
				agent.ID, len(file.Body), host, maxRenderedFile/kib,
			))
		}
	}
	return problems
}

func preloadProblems(
	rnd *render.Renderer,
	idx *knowledge.Index,
	agent knowledge.Subagent,
) []string {
	const (
		maxPreloadedSkill  = 8 * kib
		maxPreloadedSkills = 16 * kib
		budgetReason       = "a preload injects the whole skill into the agent's context"
	)

	var problems []string
	total := 0
	for _, id := range agent.PreloadSkills {
		skill, ok := idx.Skill(id)
		if !ok {
			continue
		}
		body, err := rnd.RenderSkill(idx, skill, nil)
		if err != nil {
			problems = append(problems, fmt.Sprintf(
				"subagent %q preloads skill %q that does not render: %v", agent.ID, id, err,
			))
			continue
		}
		total += len(body)
		if len(body) > maxPreloadedSkill {
			problems = append(problems, fmt.Sprintf(
				"subagent %q preloads skill %q of %d bytes, over %d KiB (%s): move it to load_skills",
				agent.ID,
				id,
				len(body),
				maxPreloadedSkill/kib,
				budgetReason,
			))
		}
	}
	if total > maxPreloadedSkills {
		problems = append(problems, fmt.Sprintf(
			"subagent %q preloads %d bytes of skills, over the %d KiB total: move one skill to load_skills",
			agent.ID,
			total,
			maxPreloadedSkills/kib,
		))
	}
	return problems
}
