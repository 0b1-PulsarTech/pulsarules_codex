package agentfile

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func resolved(req Request, host subagent.Host, agent knowledge.Subagent) knowledge.Subagent {
	// Only claude preloads, so only it checks the disk; the others say "when installed".
	if host == subagent.HostClaude {
		agent.PreloadSkills = slices.DeleteFunc(
			req.Index.Preloads(agent, req.Languages, req.Installed),
			func(id string) bool { return slices.Contains(req.Withheld, id) },
		)
		agent.UnusedMCP = slices.DeleteFunc(
			slices.Clone(req.MCPServers),
			agent.AllowsMCP,
		)
		return agent
	}
	for _, id := range req.Index.Preloads(agent, req.Languages, nil) {
		if slices.Contains(req.Withheld, id) {
			continue
		}
		if !slices.Contains(agent.PreloadSkills, id) && !slices.Contains(agent.LoadSkills, id) {
			agent.LoadSkills = append(slices.Clone(agent.LoadSkills), id)
		}
	}
	return agent
}
