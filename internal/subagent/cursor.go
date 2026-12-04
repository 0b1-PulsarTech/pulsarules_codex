package subagent

import "github.com/0b1-PulsarTech/pulsarules_codex/knowledge"

type cursorFront struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Readonly    bool   `yaml:"readonly,omitempty"`
}

func renderCursor(agent knowledge.Subagent, body string) (File, error) {
	// No model key: Cursor then inherits the session model, so no provider is assumed.
	front := cursorFront{
		Name: agent.ID, Description: agent.Description,
		Readonly: agent.Access == knowledge.AccessReadOnly,
	}
	return markdownFile(agent.ID+".md", front, residualContract(agent.Access), body)
}
