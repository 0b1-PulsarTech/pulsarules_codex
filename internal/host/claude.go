package host

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agentfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agents"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/antigravity"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claudelocal"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/install"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

type claudeTarget struct{}

var _ Target = claudeTarget{}

func (claudeTarget) Name() string { return "claude" }

func (claudeTarget) Present(base string) bool {
	_, err := os.Stat(filepath.Join(base, claude.RootDir))
	return err == nil
}

func (claudeTarget) Install(ctx Context) (Report, error) {
	var report Report
	claudeDir := cmp.Or(ctx.ClaudeDir, filepath.Join(ctx.Base, claude.RootDir))
	dest := filepath.Join(claudeDir, claude.SkillsSubdir)
	if err := installSkills(ctx, dest, &report); err != nil {
		return report, err
	}
	workflowDest := filepath.Join(claudeDir, "workflows")
	if err := installWorkflows(ctx, workflowDest, &report); err != nil {
		return report, err
	}
	if !ctx.NoMCP {
		if err := wireClaudeMCP(ctx, dest, &report); err != nil {
			return report, err
		}
	}
	// After the MCP step: the agents preload the navigation skills it generates.
	if err := installSubagents(
		ctx, subagent.HostClaude, agentfile.Dir(claudeDir), &report,
	); err != nil {
		return report, err
	}
	warnMissingMCP(ctx, dest, &report)
	warnShadowedSkills(ctx, claudeDir, &report)
	// The session hook already delivers the standards; Claude Code needs only the project's text.
	if !ctx.Global && !ctx.NoRules {
		if err := writeProfile(ctx, ctx.Base, agents.ProfileProject, &report); err != nil {
			return report, err
		}
		ctx.warnClaudeReading(&report)
	}
	if ctx.NoHooks {
		return report, nil
	}
	loc := claude.Location{
		TrackerServer: ctx.Tracker.Resolved().Server, Coordinator: ctx.Coordinator,
	}
	if ctx.Global {
		loc.GlobalDir = claudeDir
	} else if sameDir(ctx.UserClaudeDir, claudeDir) {
		// Rendered as a project install, this hook would resolve $CLAUDE_PROJECT_DIR in every
		// other project and fail there.
		loc.GlobalDir = claudeDir
		report.Note(
			"%s is the user Claude directory; the hook was wired as a global install",
			claudeDir,
		)
	}
	sub, err := install.Claude(
		claudeDir,
		ctx.Templates,
		loc,
		install.Wiring{SettingsFile: ctx.SettingsFile, Ignore: ctx.Ignore},
	)
	report.Merge(sub)
	if err != nil {
		return report, fmt.Errorf("install hooks: %w", err)
	}
	return report, nil
}

func (claudeTarget) Uninstall(ctx UninstallContext) (Report, error) {
	var report Report
	claudeDir := cmp.Or(ctx.ClaudeDir, filepath.Join(ctx.Base, claude.RootDir))
	if !ctx.KeepSkills {
		// Every remover runs: each one is idempotent and a later one is no less owed.
		if err := errors.Join(
			removeSkills(filepath.Join(claudeDir, claude.SkillsSubdir), &report),
			removeWorkflows(filepath.Join(claudeDir, "workflows"), &report),
			agentfile.Remove(ctx.Index, agentfile.Dir(claudeDir), &report),
		); err != nil {
			return report, err
		}
		if !ctx.Global && agents.IsProjectOnly(ctx.Base) {
			if err := removeAgents(ctx.Base, &report); err != nil {
				return report, err
			}
		}
	}
	unwireLocalMCP(ctx, &report)
	if err := unwireClaudeMCP(ctx.Base, &report); err != nil {
		return report, err
	}
	releaseGoWork(ctx, &report)
	if err := unwireClaudeHooks(claudeDir, ctx.SettingsFiles, &report); err != nil {
		return report, err
	}
	if err := disk.RemoveEmptyDir(claudeDir); err != nil {
		return report, fmt.Errorf("remove empty claude dir: %w", err)
	}
	return report, nil
}

func unwireClaudeHooks(claudeDir string, files []string, report *Report) error {
	var errs []error
	for _, settingsFile := range files {
		sub, err := install.UninstallClaude(claudeDir, settingsFile)
		if err != nil {
			if warnUnparseable(report, err) {
				continue
			}
			errs = append(errs, fmt.Errorf("uninstall hooks (%s): %w", settingsFile, err))
			continue
		}
		report.Merge(sub)
	}
	return errors.Join(errs...)
}

func unwireLocalMCP(ctx UninstallContext, report *Report) {
	if ctx.Global || ctx.ClaudeJSON == "" {
		return
	}
	res := claudelocal.Wiring{
		Claude: ctx.Claude, Base: ctx.Base, ClaudeJSON: ctx.ClaudeJSON,
	}.Unwire()
	report.Merge(Report{Notes: res.Notes, Warnings: res.Warnings})
}

func unwireClaudeMCP(repoDir string, report *Report) error {
	changed, err := mcp.Remove(repoDir)
	if err != nil {
		if warnUnparseable(report, err) {
			return nil
		}
		return fmt.Errorf("remove mcp: %w", err)
	}
	if changed {
		report.Note("unwired MCP servers from %s", filepath.Join(repoDir, ".mcp.json"))
	}
	return nil
}

func releaseGoWork(ctx UninstallContext, report *Report) {
	codexDir, _, _ := codexPaths(codexScope{ctx.Base, ctx.CodexDir, ctx.Global})
	configs := []string{
		filepath.Join(ctx.Base, ".mcp.json"), filepath.Join(codexDir, codex.ConfigFile),
		antigravity.Scope{Base: ctx.Base, Global: ctx.Global}.MCP(),
	}
	if ctx.ClaudeJSON != "" {
		configs = append(configs, ctx.ClaudeJSON)
	}
	if err := mcp.ReleaseGoWork(ctx.Base, configs...); err != nil {
		report.Warn("could not remove the generated go.work: %v", err)
	}
}
