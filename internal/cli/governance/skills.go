package governance

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"

func (cmd *Command) installedSkills(root string) func(id string) bool {
	facts := cmd.env.FactsEnv()
	facts.OpenRepo = nil
	skills := projectfacts.New(projectfacts.InputsFor(root, facts)).Skills()
	return skills.Installed
}
