package antigravity

import "path/filepath"

const (
	GlobalSubdir = ".gemini/config"
	ProjectDir   = ".agents"
	SkillsSubdir = "skills"
	RulesSubdir  = "rules"
	RuleFile     = "pulsarules.md"
	MCPFile      = "mcp_config.json"
	HooksFile    = "hooks.json"
	HookName     = "pulsarules"
	LogFileName  = "hook-execution.log"
)

type Scope struct {
	Base   string
	Global bool
}

func (scope Scope) Root() string {
	if scope.Global {
		return filepath.Join(scope.Base, filepath.FromSlash(GlobalSubdir))
	}
	return filepath.Join(scope.Base, ProjectDir)
}

func (scope Scope) Skills() string { return filepath.Join(scope.Root(), SkillsSubdir) }

func (scope Scope) Rule() string { return filepath.Join(scope.Root(), RulesSubdir, RuleFile) }

func (scope Scope) MCP() string { return filepath.Join(scope.Root(), MCPFile) }

func (scope Scope) Hooks() string { return filepath.Join(scope.Root(), HooksFile) }

func (scope Scope) Cwd() string {
	if scope.Global {
		// No repository, so the agent starts each server in the workspace it opened.
		return ""
	}
	return scope.Base
}
