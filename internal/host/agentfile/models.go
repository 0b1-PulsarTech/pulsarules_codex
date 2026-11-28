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
}
