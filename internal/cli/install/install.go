package install

import (
	"fmt"
	"io/fs"
	"os"

	"golang.org/x/term"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func (cmd *Command) Run(
	index *knowledge.Index,
	templates fs.FS,
	renderer *render.Renderer,
	targets *host.Registry,
) error {
	shared := host.Context{Templates: templates, Index: index, Renderer: renderer}
	if err := cmd.install(shared, targets); err != nil {
		return fmt.Errorf("install: %w", err)
	}
	return nil
}

func (cmd *Command) ProjectDir() string { return cmd.project }

func (cmd *Command) install(shared host.Context, registry *host.Registry) error {
	cfg, err := resolveInstallConfig(cmd)
	if err != nil {
		return err
	}
	targets := cmd.targets()
	if cmd.printHooks {
		return printHooksBlock(cfg, targets)
	}

	// Refuse before any prompt: a question about an install that cannot happen is noise.
	if err = registry.Check(targets); err != nil {
		return err
	}
	if cfg.global {
		if err = registry.CheckGlobal(targets); err != nil {
			return err
		}
	}
	console := newPrompter(os.Stdin, os.Stdout)
	console.isTerminal = term.IsTerminal(int(os.Stdin.Fd()))
	ctx, err := newTargetContext(cmd, cfg, shared, console)
	if err != nil {
		return err
	}
	printed := map[string]bool{}
	for _, name := range targets {
		report, installErr := registry.Install(name, ctx)
		// Two targets can raise the same warning from one shared check.
		report.WithoutSeen(printed).Print(os.Stdout, os.Stderr)
		if installErr != nil {
			// The target registry's Install already wraps this as
			// `install target %q: %w`; re-wrapping here would double it.
			return installErr
		}
	}

	return installPostTargets(cmd, cfg)
}

func newTargetContext(
	cmd *Command,
	cfg installConfig,
	shared host.Context,
	console *prompter,
) (host.Context, error) {
	if err := applyOverlays(cmd, cfg.absBase, shared.Index, os.Stderr); err != nil {
		return host.Context{}, err
	}
	facts := loadFacts(cmd, cfg, os.Stderr)
	if err := applySelectedLayout(cmd, facts.file, shared.Index, console); err != nil {
		return host.Context{}, fmt.Errorf("apply layout: %w", err)
	}
	languages, isChosen, err := resolveLanguages(cfg, facts)
	if err != nil {
		return host.Context{}, err
	}

	choice, err := resolveSelection(cmd, shared.Index, console)
	if err != nil {
		return host.Context{}, err
	}
	choice.Languages, choice.NeutralOnly = languages, isNeutralOnly(cfg, facts)
	ids, pulled := choice.Resolve(shared.Index)
	printDependencyPulls(os.Stdout, pulled)
	shared.MCPSettings, shared.GoModules = mcpConfig(cfg, facts)
	routerFilter := cmd.routerSkills(shared.Index, choice, ids, shared.MCPSettings)
	shared.Base = cfg.absBase
	shared.Global = cfg.global
	shared.ClaudeDir = cfg.claudeDir
	shared.UserClaudeDir = cfg.userClaudeDir
	shared.CodexDir = cfg.codexDir
	shared.IDs = ids
	subagents, skipped, err := resolveSubagents(cmd, shared.Index, ids, languages)
	if err != nil {
		return host.Context{}, err
	}
	printSkippedSubagents(os.Stdout, skipped)
	shared.Subagents = subagents
	shared.Models = subagentModels(cfg, facts, cmd.env.UserConfigDir, os.Stderr)
	shared.RouterFilter = routerFilter
	shared.NoMCP = cmd.noMCP
	shared.Ignore = excludeInstalled(cmd, cfg).ignore
	shared.TrackerMCP, shared.Tracker = trackerConfig(cfg, facts)
	shared.FactInputs = facts.in
	if err = cmd.claudeLocal(&shared); err != nil {
		return host.Context{}, err
	}
	shared.NoHooks = cmd.noHooks
	shared.SettingsFile = cfg.settingsFile
	shared.Languages = languages
	shared.PruneLanguages = isChosen
	return shared, nil
}

type installConfig struct {
	absBase       string
	claudeDir     string
	userClaudeDir string
	codexDir      string
	global        bool
	isAll         bool
	settingsFile  string
	gitHooks      []string
	ignore        gitignore.Mode
}

func resolveInstallConfig(cmd *Command) (installConfig, error) {
	scope := flags.Scope{Global: cmd.global, Project: cmd.project}.WithEnv(cmd.env)
	absBase, err := flags.BaseDir(scope)
	if err != nil {
		return installConfig{}, fmt.Errorf("base dir: %w", err)
	}
	userClaudeDir, err := flags.UserClaudeDir(scope)
	if err != nil {
		return installConfig{}, fmt.Errorf("claude dir: %w", err)
	}
	var claudeDir, codexDir string
	if cmd.global {
		claudeDir = userClaudeDir
		if codexDir, err = flags.UserCodexDir(scope); err != nil {
			return installConfig{}, fmt.Errorf("codex dir: %w", err)
		}
	}
	hooksScope, err := flags.ParseHooksScope(cmd.hooksScope)
	if err != nil {
		return installConfig{}, fmt.Errorf("settings file: %w", err)
	}
	gitHooks, err := resolveGitHooks(cmd)
	if err != nil {
		return installConfig{}, err
	}
	ignore, err := resolveIgnoreMode(cmd, absBase)
	if err != nil {
		return installConfig{}, err
	}
	return installConfig{
		absBase:       absBase,
		claudeDir:     claudeDir,
		userClaudeDir: userClaudeDir,
		codexDir:      codexDir,
		global:        cmd.global,
		isAll:         cmd.all,
		settingsFile:  hooksScope.File(),
		gitHooks:      gitHooks,
		ignore:        ignore,
	}, nil
}
