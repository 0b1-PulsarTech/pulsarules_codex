package subagent

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func claudeDenied(agent knowledge.Subagent) ([]string, error) {
	denied := []string{"Agent"}
	switch agent.Access {
	case knowledge.AccessReadOnly:
		denied = append(denied, "Write", "Edit", "NotebookEdit")
	case knowledge.AccessPlanFile:
		denied = append(denied, "Edit", "NotebookEdit")
	}
	extra := map[string][]string{"shell": {"Bash"}, "web": {"WebFetch", "WebSearch"}}
	for _, tool := range agent.DenyTools {
		names, ok := extra[tool]
		if !ok {
			return nil, fmt.Errorf("subagent %q: %w: %q", agent.ID, ErrUnknownTool, tool)
		}
		denied = append(denied, names...)
	}
	for _, server := range agent.UnusedMCP {
		denied = append(denied, "mcp__"+server)
	}
	return ordered.Dedupe(denied), nil
}

func opencodeDenied(agent knowledge.Subagent) ([]string, error) {
	denied := []string{"subagent"}
	if slices.Contains(
		[]knowledge.SubagentAccess{knowledge.AccessReadOnly, knowledge.AccessPlanFile},
		agent.Access,
	) {
		denied = append(denied, "edit")
	}
	extra := map[string][]string{"shell": {"shell"}, "web": {"webfetch", "websearch"}}
	for _, tool := range agent.DenyTools {
		names, ok := extra[tool]
		if !ok {
			return nil, fmt.Errorf("subagent %q: %w: %q", agent.ID, ErrUnknownTool, tool)
		}
		denied = append(denied, names...)
	}
	return ordered.Dedupe(denied), nil
}

func accessContract(access knowledge.SubagentAccess) (string, error) {
	text, ok := map[knowledge.SubagentAccess]string{
		knowledge.AccessReadOnly: "You are read-only: never create, edit, move or delete a file, " +
			"and never write one through the shell.",
		knowledge.AccessWriter: "You may edit files only inside the scope the brief names.",
		knowledge.AccessTestsOnly: "Edit test files only and never change production code; " +
			"report a defect instead of fixing it.",
		knowledge.AccessPlanFile: "Write only the single plan file the brief names. " +
			"If you cannot write it, return the plan as your final message.",
	}[access]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownAccess, access)
	}
	return text, nil
}

func residualContract(access knowledge.SubagentAccess) string {
	if access == knowledge.AccessWriter {
		return ""
	}
	text, _ := accessContract(access)
	return text
}
