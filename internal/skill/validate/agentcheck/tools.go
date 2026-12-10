package agentcheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func agentMCP(agent knowledge.Subagent) []string {
	const mcpWildcard = knowledge.MCPAll

	report := func(format string, args ...any) string {
		return fmt.Sprintf("subagent %q "+format, append([]any{agent.ID}, args...)...)
	}
	// A nil list is an absent declaration; `mcp: []` is the explicit "no server".
	if agent.MCP == nil {
		return []string{report("declares no mcp servers, want mcp: [] or a server list")}
	}
	var problems []string
	managed := mcpserver.ManagedNames()
	for pos, server := range agent.MCP {
		switch {
		case strings.TrimSpace(server) == "":
			problems = append(problems, report("has a blank mcp server name"))
		case server == mcpWildcard && agent.Access != knowledge.AccessWriter:
			problems = append(problems, report(
				"declares every mcp server but its access is %s, want named servers", agent.Access,
			))
		case strings.HasPrefix(server, "mcp__"):
			problems = append(problems, report(
				"has mcp entry %q, want a server name without the mcp__ prefix", server,
			))
		case slices.Contains(agent.MCP[:pos], server):
			problems = append(problems, report("lists mcp server %q twice", server))
		case server != mcpWildcard && !slices.Contains(managed, server):
			problems = append(problems, report(
				"has unknown mcp server %q, want one of %s (the tracker is always allowed)",
				server, strings.Join(managed, ", "),
			))
		}
	}
	if slices.Contains(agent.MCP, mcpWildcard) && len(agent.MCP) > 1 {
		problems = append(problems, report("mixes %q with named mcp servers", mcpWildcard))
	}
	return problems
}
