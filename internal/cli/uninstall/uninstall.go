package uninstall

import (
	"errors"
	"fmt"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/install"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitexclude"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func (cmd *Command) Run(index *knowledge.Index, targets *host.Registry) error {
	if err := cmd.uninstall(index, targets); err != nil {
		return fmt.Errorf("uninstall: %w", err)
	}
	return nil
}

func (cmd *Command) ProjectDir() string { return cmd.project }

func (cmd *Command) uninstall(index *knowledge.Index, registry *host.Registry) error {
	ctx, err := uninstallContext(cmd, index)
	if err != nil {
		return err
	}

	// No default target: with none given, every layout found on disk is unwired.
	targets, err := resolveTargets(cmd, registry, ctx.Base)
	if err != nil {
		return err
	}

	errs := uninstallTargets(registry, targets, ctx)
	if !cmd.global {
		errs = append(errs, uninstallProjectWide(ctx.Base)...)
	}

	if len(errs) > 0 {
		const retryHint = "uninstall did not finish cleanly; every step is idempotent, " +
			"so re-running will finish the job"
		_, _ = fmt.Fprintln(os.Stderr, retryHint)
		return errors.Join(errs...)
	}
	return nil
}

func uninstallProjectWide(absBase string) []error {
	// Git hooks and the language config belong to one repository, never a home directory.
	var errs []error
	gitReport, hookErr := install.UninstallGit(absBase)
	gitReport.Print(os.Stdout, os.Stderr)
	if hookErr != nil {
		errs = append(errs, hookErr)
	}
	if langErr := removeLanguageConfig(absBase); langErr != nil {
		errs = append(errs, langErr)
	}
	note, excludeErr := gitexclude.Remove(absBase)
	if excludeErr != nil {
		// Install fell back to .gitignore files for this case, so a stuck exclude file is no failure.
		_, _ = fmt.Fprintf(
			os.Stderr,
			"warning: git exclude: %s\n",
			printable.Line(excludeErr.Error()),
		)
	}
	if note != "" {
		_, _ = fmt.Println(note)
	}
	return errs
}

func uninstallContext(cmd *Command, index *knowledge.Index) (host.UninstallContext, error) {
	scope := flags.Scope{Global: cmd.global, Project: cmd.project}.WithEnv(cmd.env)
	absBase, err := flags.BaseDir(scope)
	if err != nil {
		return host.UninstallContext{}, fmt.Errorf("base dir: %w", err)
	}
	var claudeDir, codexDir string
	if cmd.global {
		if claudeDir, err = flags.UserClaudeDir(scope); err != nil {
			return host.UninstallContext{}, fmt.Errorf("claude dir: %w", err)
		}
		if codexDir, err = flags.UserCodexDir(scope); err != nil {
			return host.UninstallContext{}, fmt.Errorf("codex dir: %w", err)
		}
	}
	hooksScope, err := flags.ParseHooksScope(cmd.hooksScope)
	if err != nil {
		return host.UninstallContext{}, fmt.Errorf("settings files: %w", err)
	}
	client, claudeJSON, err := cmd.env.LocalClaude()
	if err != nil {
		return host.UninstallContext{}, err
	}
	ctx := host.UninstallContext{
		Index:         index,
		Base:          absBase,
		Global:        cmd.global,
		ClaudeDir:     claudeDir,
		CodexDir:      codexDir,
		SettingsFiles: hooksScope.Files(),
		KeepSkills:    cmd.keepSkills,
		ClaudeJSON:    claudeJSON,
	}
	if client.Path != "" {
		ctx.Claude = client
	}
	return ctx, nil
}

func uninstallTargets(
	registry *host.Registry,
	targets []string,
	ctx host.UninstallContext,
) []error {
	var errs []error
	for _, name := range targets {
		report, uninstallErr := registry.Uninstall(name, ctx)
		report.Print(os.Stdout, os.Stderr)
		if uninstallErr != nil {
			// The target registry's Uninstall already wraps this as
			// `uninstall target %q: %w`; re-wrapping here would double it.
			errs = append(errs, uninstallErr)
		}
	}
	return errs
}

func removeLanguageConfig(absBase string) error {
	removed, err := detect.RemoveConfig(absBase)
	if err != nil {
		return err
	}
	// Project-wide, not per-target, so it is removed once here; install no longer reads it,
	// so only a leftover from an older version is left to clean up.
	if removed {
		_, _ = fmt.Println("removed", detect.ConfigFileName)
	}
	return nil
}

func resolveTargets(cmd *Command, reg *host.Registry, base string) ([]string, error) {
	explicit := cmd.target
	if len(explicit) == 0 && cmd.global {
		// Only claude, codex and antigravity have a global layout; detection under the home
		// directory would also match a user's own AGENTS.md or .opencode.
		return []string{"claude", "codex", "antigravity"}, nil
	}
	if len(explicit) == 0 {
		return reg.DetectTargets(base), nil
	}
	if err := reg.Check(explicit); err != nil {
		return nil, err
	}
	return explicit, nil
}
