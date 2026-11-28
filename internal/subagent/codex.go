package subagent

import (
	"fmt"
	"slices"
	"strings"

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
	out.WriteString("name = " + tomlBasic(agent.ID) + "\n")
	out.WriteString("description = " + tomlBasic(agent.Description) + "\n")
	out.WriteString("model_reasoning_effort = " + tomlBasic(effort) + "\n")
	out.WriteString("developer_instructions = " + tomlMultiline(instructions) + "\n")
	if slices.Contains(agent.DenyTools, "shell") {
		out.WriteString("\n[features]\nshell_tool = false\n")
	}
	return File{Name: agent.ID + ".toml", Body: []byte(out.String())}, nil
}
