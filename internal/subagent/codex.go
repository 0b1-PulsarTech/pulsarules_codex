package subagent

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent/tomlstr"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func renderCodex(agent knowledge.Subagent, body string) (File, error) {
	effort, err := codexEffort(agent.Tier)
	if err != nil {
		return File{}, fmt.Errorf("subagent %q: %w", agent.ID, err)
	}
	contract, err := accessContract(agent.Access)
	if err != nil {
		return File{}, fmt.Errorf("subagent %q: %w", agent.ID, err)
	}
	instructions := contract + "\n\n" + strings.TrimSpace(body) + "\n"
	var out strings.Builder
	out.WriteString("# " + installedLine() + "\n")
	out.WriteString("name = " + tomlstr.Basic(agent.ID) + "\n")
	out.WriteString("description = " + tomlstr.Basic(agent.Description) + "\n")
	out.WriteString("model_reasoning_effort = " + tomlstr.Basic(effort) + "\n")
	out.WriteString("developer_instructions = " + tomlstr.Multiline(instructions) + "\n")
	if slices.Contains(agent.DenyTools, "shell") {
		out.WriteString("\n[features]\nshell_tool = false\n")
	}
	return File{Name: agent.ID + ".toml", Body: []byte(out.String())}, nil
}
