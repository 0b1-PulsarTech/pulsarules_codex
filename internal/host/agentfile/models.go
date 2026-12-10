package agentfile

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Dest struct {
	Host subagent.Host
	Dir  string
}

type Request struct {
	Index         *knowledge.Index
	Renderer      *render.Renderer
	IDs           []string
	Global        bool
	UserClaudeDir string
	Ignore        gitignore.Mode
	// Languages are the project's, empty meaning every language; Installed says which skills
	// are on disk, nil meaning all; Withheld are skills this install deliberately did not write.
	Languages []string
	Installed func(id string) bool
	Withheld  []string
	// MCPServers are the servers configured for the project; a claude agent denies those it
	// does not declare.
	MCPServers []string
	// Models override a host's built-in tier models; hosts with no entry keep the defaults.
	Models subagent.Models
}
