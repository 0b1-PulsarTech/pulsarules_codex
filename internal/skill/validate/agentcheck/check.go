package agentcheck

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Subagents(idx *knowledge.Index) []string {
	const maxTotalDescriptions = 6000

	var problems []string
	total := 0
	for _, agent := range idx.Subagents {
		total += len(agent.Description)
		problems = append(problems, agentIdentity(agent)...)
		problems = append(problems, agentEnums(agent)...)
		problems = append(problems, agentSkills(idx, agent)...)
		problems = append(problems, agentCompositions(idx, agent)...)
		problems = append(problems, agentBody(idx, agent)...)
	}
	if total > maxTotalDescriptions {
		problems = append(problems, fmt.Sprintf(
			"subagent descriptions total %d chars, over the %d budget", total, maxTotalDescriptions,
		))
	}
	return problems
}
