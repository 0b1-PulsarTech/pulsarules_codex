package subagent

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type claudeFront struct {
	Name            string   `yaml:"name"`
	Description     string   `yaml:"description"`
	Model           string   `yaml:"model"`
	Effort          string   `yaml:"effort,omitempty"`
	DisallowedTools string   `yaml:"disallowedTools"`
	Skills          []string `yaml:"skills,omitempty"`
}

func renderClaude(agent knowledge.Subagent, body string, models TierModels) (File, error) {
	model, err := claudeModel(agent.Tier)
	if err != nil {
		return File{}, fmt.Errorf("subagent %q: %w", agent.ID, err)
	}
	model = cmp.Or(models[agent.Tier], model)
	effort, err := claudeEffort(agent.Tier)
	if err != nil {
		return File{}, fmt.Errorf("subagent %q: %w", agent.ID, err)
	}
	denied, err := claudeDenied(agent)
	if err != nil {
		return File{}, err
	}
	front := claudeFront{
		Name: agent.ID, Description: agent.Description, Model: model, Effort: effort,
		DisallowedTools: strings.Join(denied, ", "), Skills: agent.PreloadSkills,
	}
	return markdownFile(agent.ID+".md", front, residualContract(agent.Access), body)
}
