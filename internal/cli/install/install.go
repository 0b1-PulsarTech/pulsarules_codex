package install

import (
	"fmt"
	"io/fs"
	"os"
	"slices"

	"golang.org/x/term"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	posturecli "github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/posture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/posture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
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
	if err := cmd.applyComponents(); err != nil {
		return err
	}
	cfg, err := resolveInstallConfig(cmd)
	if err != nil {
		return err
	}
	coordinator, err := cmd.coordinator.Setting(cmd.global)
	if err != nil {
		return err
	}
	targets := cmd.targets()
	if cmd.printHooks {
		return printHooksBlock(os.Stdout, cfg, targets, coordinator)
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
	ctx.Coordinator = coordinator
	printed := map[string]bool{}
	for _, name := range targets {
		report, installErr := registry.Install(name, ctx)
		// Two targets can raise the same warning from one shared check.
		fresh := report.WithoutSeen(printed)
		fresh.Print(os.Stdout, os.Stderr)
		if installErr != nil {
			// The target registry's Install already wraps this as
			// `install target %q: %w`; re-wrapping here would double it.
			return installErr
		}
	}

	cmd.warnMissingPosture(shared.Templates, targets)
	return installPostTargets(cmd, cfg)
}

func (cmd *Command) warnMissingPosture(templates fs.FS, targets []string) {
	var rpt report.Report
	missing, err := missingPosture(cmd.env, templates, targets)
	if err != nil {
		// The install is done by now, so a check that cannot run only says so.
		rpt.Warn("posture check skipped: %v", err)
	}
	for _, agent := range missing {
		rpt.Warn("posture missing for %s: run pulsarules_cli posture --apply", agent)
	}
	rpt.Print(os.Stdout, os.Stderr)
}

func missingPosture(env flags.Environment, templates fs.FS, targets []string) ([]string, error) {
	if env.Home == "" {
		return nil, nil
	}
	homes, err := posturecli.HomesFor(flags.Scope{}.WithEnv(env), env.XDGConfigHome)
	if err != nil {
		return nil, fmt.Errorf("locate agents: %w", err)
	}
	var text string
	if text, err = contract.Posture(templates); err != nil {
		return nil, fmt.Errorf("load posture: %w", err)
	}
	var missing []string
	for _, step := range posture.Plan(homes, text, posture.IntentWrite) {
		isPending := step.Action == posture.ActionWrite || step.Action == posture.ActionBlocked
		if isPending && slices.Contains(targets, step.Host) &&
			!slices.Contains(missing, step.Host) {
			missing = append(missing, step.Host)
		}
	}
	return missing, nil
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
