package host

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agents"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claudelocal"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/langprune"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/digest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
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
	Models        subagent.Models
	RouterFilter  []string
	NoMCP         bool
	NoRules       bool
	// KeepSkills leaves the skill tree and its workflows exactly as found.
	KeepSkills   bool
	Ignore       gitignore.Mode
	TrackerMCP   bool
	Tracker      trackername.Names
	Coordinator  hookset.Coordinator
	NoHooks      bool
	SettingsFile string
	Languages    detect.Set
	// PruneLanguages is set when the language set was chosen (config or flag), or holds no language
	// a skill targets; a merely detected set is a guess.
	PruneLanguages bool
	// KeepUnserved is set when no language is known for sure, so no skill is removed for lacking one.
	KeepUnserved bool
	MCPSettings  mcpserver.Settings
	GoModules    []string
	// Claude is nil when the claude command is missing; the project .mcp.json is used then.
	Claude     claudelocal.Claude
	ClaudeJSON string
	// FactInputs rebuild the MCP facts after this install has wired its own servers.
	FactInputs projectfacts.Inputs
	// InstalledVersion is nil when the caller does not look at the host commands.
	InstalledVersion func(command string) string
}

func (ctx Context) languages() langprune.Selection {
	return langprune.Selection{
		Index: ctx.Index, Languages: ctx.Languages, IDs: ctx.IDs,
	}
}

func (ctx Context) noteKept(kept []string, report *Report) {
	if hint := ctx.languages().KeptHint(kept); hint != "" && !ctx.Global {
		report.Warn("%s", hint)
	}
}

func (ctx Context) warnClaudeReading(report *Report) {
	if ctx.InstalledVersion != nil {
		if warning := claude.VersionWarning(ctx.InstalledVersion("claude")); warning != "" {
			report.Warn("%s", warning)
		}
	}
	agents.WarnShadows(ctx.Base, ctx.UserClaudeDir, report)
}

func (ctx Context) MCPRequest() mcp.Request {
	req := mcp.Request{
		Languages: ctx.Languages.Sorted(), Settings: ctx.MCPSettings, GoModules: ctx.GoModules,
	}
	// A user-level install belongs to no repository, so there is no go.work to generate.
	if !ctx.Global {
		req.Repo = ctx.Base
	}
	return req
}

type UninstallContext struct {
	Index         *knowledge.Index
	Base          string
	Global        bool
	ClaudeDir     string
	CodexDir      string
	SettingsFiles []string
	KeepSkills    bool
	Claude        claudelocal.Claude
	ClaudeJSON    string
}

type Target interface {
	Name() string
	Present(base string) bool
	Install(ctx Context) (Report, error)
	Uninstall(ctx UninstallContext) (Report, error)
}

type Report = report.Report

func skillInstalled(ctx Context, root string) func(string) bool {
	return func(id string) bool {
		for _, base := range []string{root, ctx.UserClaudeDir} {
			if base == "" {
				continue
			}
			path := filepath.Join(base, claude.SkillsSubdir, id, "SKILL.md")
			if _, err := os.Stat(path); err == nil {
				return true
			}
		}
		return false
	}
}

func digestSelection(ctx Context) digest.Selection {
	return digest.Selection{IDs: ctx.IDs, First: ctx.Languages.Strings()}
}

func noGoplsWarning() string {
	return "gopls not on PATH; skipping gopls MCP + gopls-navigation skill " +
		"(install: " + mcpserver.InstallFor("gopls") + ")"
}

func mcpLocation(ctx Context) string {
	if ctx.Claude != nil {
		return "Claude local scope"
	}
	return filepath.Join(ctx.Base, ".mcp.json")
}
