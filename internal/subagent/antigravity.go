package subagent

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type antigravityFront struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Skills      []string `yaml:"skills,omitempty"`
	MainAgent   bool     `yaml:"mainAgent"`
	Subagent    bool     `yaml:"subagent"`
	Model       string   `yaml:"model"`
}

func antigravityModel(tier knowledge.SubagentTier) (string, error) {
	return byTier(map[knowledge.SubagentTier]string{
		knowledge.TierFast:     "flash",
		knowledge.TierStandard: "pro",
		knowledge.TierDeep:     "pro",
	}, tier)
}

func antigravitySkills(agent knowledge.Subagent) []string {
	paths := make([]string, 0, len(agent.PreloadSkills))
	for _, id := range agent.PreloadSkills {
		paths = append(paths, "skills/"+id)
	}
	return paths
}

func antigravityDenials(agent knowledge.Subagent) string {
	var text string
	if slices.Contains(agent.DenyTools, "shell") {
		text += "Do not run shell commands. "
	}
	if slices.Contains(agent.DenyTools, "web") {
		text += "Do not fetch web pages or search the web."
	}
	return text
}

func renderAntigravity(agent knowledge.Subagent, body string, models TierModels) (File, error) {
	model, err := antigravityModel(agent.Tier)
	if err != nil {
		return File{}, fmt.Errorf("subagent %q: %w", agent.ID, err)
	}
	model = cmp.Or(models[agent.Tier], model)
	front := antigravityFront{
		Name: agent.ID, Description: agent.Description, Skills: antigravitySkills(agent),
		Subagent: true, Model: model,
	}
	return markdownFile(
		agent.ID+".md", front, residualContract(agent.Access), antigravityDenials(agent), body,
	)
}
