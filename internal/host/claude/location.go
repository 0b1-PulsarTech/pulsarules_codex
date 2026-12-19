package claude

import (
	"path"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

const (
	RootDir      = ".claude"
	SkillsSubdir = "skills"
	projectDir   = `"$CLAUDE_PROJECT_DIR/` + RootDir
)

type Location struct {
	// GlobalDir is empty for a project install, whose files are found through $CLAUDE_PROJECT_DIR.
	GlobalDir string
	// TrackerServer is the configured tracker MCP server name; empty means the default.
	TrackerServer string
	// Coordinator runs the coordinator hook profile in the directories under Dir (global only).
	Coordinator hookset.Coordinator
}

func (loc Location) isGlobal() bool { return loc.GlobalDir != "" }

func (loc Location) scriptPath() string {
	if loc.isGlobal() {
		dir := filepath.ToSlash(loc.GlobalDir)
		return hookset.ShellQuote(path.Join(dir, hookset.HooksSubdir, hookset.ScriptName))
	}
	return projectDir + `/` + hookset.HooksSubdir + `/` + hookset.ScriptName + `"`
}

func (loc Location) command(mode string) string {
	return "bash " + loc.scriptPath() + " " + mode
}

func (loc Location) scriptValues(listSeparator rune) hookset.ScriptValues {
	values := loc.baseValues(listSeparator)
	if loc.customTracker() {
		values.TrackerServer = hookset.ShellQuote(loc.TrackerServer)
	}
	if loc.isGlobal() && loc.Coordinator.Dir != "" {
		values.CoordinatorDir = hookset.ShellQuote(loc.Coordinator.Dir)
		values.CoordinatorTracker = hookset.ShellQuote(loc.Coordinator.Tracker)
	}
	return values
}

func (loc Location) customTracker() bool {
	return loc.TrackerServer != "" && loc.TrackerServer != trackername.DefaultServer
}

func (loc Location) baseValues(listSeparator rune) hookset.ScriptValues {
	const logFileName = "hook-execution.log"
	// The user config follows CLAUDE_CONFIG_DIR as Claude itself does; the project file is .mcp.json.
	mcpConfig := hookset.JoinShellList(
		listSeparator,
		`"$CLAUDE_PROJECT_DIR/.mcp.json"`,
		`"${CLAUDE_CONFIG_DIR:-$HOME}/.claude.json"`,
	)
	if !loc.isGlobal() {
		return hookset.ScriptValues{
			Bin: projectDir + `/` + hookset.BinSubdir + `/` + selfbin.Name + `"`,
			// The user directory follows Claude's own CLAUDE_CONFIG_DIR; a project script has no
			// other way to know where a global install put its skills.
			SkillsDirs: hookset.JoinShellList(
				listSeparator,
				projectDir+`/`+SkillsSubdir+`"`,
				`"${CLAUDE_CONFIG_DIR:-$HOME/`+RootDir+`}/`+SkillsSubdir+`"`,
			),
			Log:         projectDir + `/` + logFileName + `"`,
			ProjectRoot: `"$CLAUDE_PROJECT_DIR"`,
			MCPConfig:   mcpConfig,
		}
	}
	dir := filepath.ToSlash(loc.GlobalDir)
	return hookset.ScriptValues{
		Bin: hookset.ShellQuote(path.Join(dir, hookset.BinSubdir, selfbin.Name)),
		SkillsDirs: hookset.JoinShellList(
			listSeparator,
			projectDir+`/`+SkillsSubdir+`"`,
			hookset.ShellQuote(path.Join(dir, SkillsSubdir)),
		),
		Log:         hookset.ShellQuote(path.Join(dir, logFileName)),
		DeferTo:     projectDir + `/` + hookset.HooksSubdir + `/` + hookset.ScriptName + `"`,
		ProjectRoot: `"$CLAUDE_PROJECT_DIR"`,
		MCPConfig:   mcpConfig,
	}
}

func (loc Location) block() hookset.Block {
	return hookset.BuildBlock(
		loc.command, func(event hook.Event) (string, bool) {
			if event.Tracker && loc.isGlobal() && loc.Coordinator.Tracker != "" {
				server := trackername.Names{Server: loc.TrackerServer}.Resolved().Server
				return trackername.FamilyMatcher(server, loc.Coordinator.Tracker), true
			}
			if event.Tracker && loc.customTracker() {
				return trackername.Matcher(loc.TrackerServer), true
			}
			return event.Matcher, true
		},
	)
}
