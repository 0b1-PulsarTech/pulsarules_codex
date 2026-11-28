package subagent

import "github.com/0b1-PulsarTech/pulsarules_codex/knowledge"

type opencodeRule struct {
	Action   string `yaml:"action"`
	Resource string `yaml:"resource"`
	Effect   string `yaml:"effect"`
}

type opencodeFront struct {
	Description string         `yaml:"description"`
	Mode        string         `yaml:"mode"`
	Permissions []opencodeRule `yaml:"permissions"`
}

func renderOpencode(agent knowledge.Subagent, body string) (File, error) {
	denied, err := opencodeDenied(agent)
	if err != nil {
		return File{}, err
	}
	front := opencodeFront{Description: agent.Description, Mode: "subagent"}
	for _, action := range denied {
		front.Permissions = append(
			front.Permissions, opencodeRule{Action: action, Resource: "*", Effect: "deny"},
		)
	}
	return markdownFile(agent.ID+".md", front, residualContract(agent.Access), body)
}
