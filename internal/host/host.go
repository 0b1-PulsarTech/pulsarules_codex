package host

import (
	"io/fs"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Context struct {
	Templates     fs.FS
	Index         *knowledge.Index
	Renderer      *render.Renderer
	Base          string
	Global        bool
	ClaudeDir     string
	UserClaudeDir string
	CodexDir      string
	IDs           []string
	Subagents     []string
	RouterFilter  []string
	NoMCP         bool
	Ignore        gitignore.Mode
	TrackerMCP    bool
	Tracker       trackername.Names
	NoHooks       bool
	SettingsFile  string
	Languages     detect.Set
	// FactInputs rebuild the MCP facts after this install has wired its own servers.
	FactInputs projectfacts.Inputs
}

type UninstallContext struct {
	Index         *knowledge.Index
	Base          string
	Global        bool
	ClaudeDir     string
	CodexDir      string
	SettingsFiles []string
	KeepSkills    bool
}

type Target interface {
	Name() string
	Present(base string) bool
	Install(ctx Context) (Report, error)
	Uninstall(ctx UninstallContext) (Report, error)
}

type Report = report.Report
