package mcp

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Request struct {
	Repo      string
	Languages []language.ID
	Settings  mcpserver.Settings
	GoModules []string
}
