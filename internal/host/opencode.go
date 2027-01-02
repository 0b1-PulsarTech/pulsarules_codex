package host

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agentfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agents"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/install"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/opencode"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

type opencodeTarget struct{}

var _ Target = opencodeTarget{}

func (opencodeTarget) Name() string { return "opencode" }

func (opencodeTarget) ProjectOnly() {}

func (opencodeTarget) Present(base string) bool {
	if _, err := os.Stat(filepath.Join(base, ".opencode")); err == nil {
		return true
	}
	_, err := os.Stat(filepath.Join(base, "opencode.json"))
	return err == nil
}

func (opencodeTarget) Install(ctx Context) (Report, error) {
	var report Report
	dest := filepath.Join(ctx.Base, opencode.SkillsSubdir)
	if err := installSkills(ctx, dest, &report); err != nil {
		return report, err
	}
	if !ctx.NoMCP {
		if err := navigationSkills(ctx, dest, &report); err != nil {
			return report, err
		}
	}
	if err := writeAgents(ctx, &report); err != nil {
		return report, err
	}
	agentsDir := agentfile.Dir(filepath.Join(ctx.Base, ".opencode"))
	if err := installSubagents(ctx, subagent.HostOpencode, agentsDir, &report); err != nil {
		return report, err
	}
	if err := retireLegacyAgents(ctx.Base, &report); err != nil {
		return report, err
	}
	if err := wireOpencodeConfig(ctx); err != nil {
		return report, fmt.Errorf("wire opencode config: %w", err)
	}
	if !ctx.NoHooks {
		sub, installErr := install.Opencode(ctx.Base, ctx.Templates, ctx.Ignore)
		report.Merge(sub)
		if installErr != nil {
			report.Warn("opencode plugin: %v", installErr)
		}
		if ctx.InstalledVersion != nil {
			if warning := opencode.VersionWarning(ctx.InstalledVersion("opencode")); warning != "" {
				report.Warn("%s", warning)
			}
		}
	}
	report.Note("wired opencode: %s", filepath.Join(ctx.Base, "opencode.json"))
	return report, nil
}

func wireOpencodeConfig(ctx Context) error {
	if ctx.NoMCP {
		return opencode.WireConfigWithoutMCP(ctx.Base)
	}
	// A server not on PATH is skipped unreported here; only the claude target reports it.
	servers := mcpserver.Resolve(ctx.Languages.Sorted(), ctx.MCPSettings).Servers
	return opencode.WireConfig(ctx.Base, servers)
}

func (opencodeTarget) Uninstall(ctx UninstallContext) (Report, error) {
	var report Report
	if !ctx.KeepSkills {
		dest := filepath.Join(ctx.Base, opencode.SkillsSubdir)
		if err := removeSkills(dest, &report); err != nil {
			return report, err
		}
		if err := removeAgents(ctx.Base, &report); err != nil {
			return report, err
		}
		if err := agentfile.Remove(
			ctx.Index, agentfile.Dir(filepath.Join(ctx.Base, ".opencode")), &report,
		); err != nil {
			return report, err
		}
	}
	if err := unwireOpencodeConfig(ctx.Base, &report); err != nil {
		return report, err
	}
	sub, err := install.UninstallOpencode(ctx.Base)
	if err != nil {
		return report, fmt.Errorf("uninstall opencode plugin: %w", err)
	}
	report.Merge(sub)
	if err = disk.RemoveEmptyDir(filepath.Join(ctx.Base, ".opencode")); err != nil {
		return report, fmt.Errorf("remove empty opencode dir: %w", err)
	}
	return report, nil
}

func retireLegacyAgents(base string, report *Report) error {
	removed, warning, err := opencode.RetireLegacyAgents(base)
	if err != nil {
		return fmt.Errorf("retire legacy agents: %w", err)
	}
	if removed {
		report.Note(
			"retired legacy %s (superseded by %s)",
			filepath.Join(base, ".opencode", "AGENTS.md"),
			filepath.Join(base, "AGENTS.md"),
		)
	} else if warning != "" {
		report.Warn("%s", warning)
	}
	return nil
}

func unwireOpencodeConfig(projectDir string, report *Report) error {
	changed, err := opencode.UnwireConfig(projectDir)
	if err != nil {
		if warnUnparseable(report, err) {
			return nil
		}
		return fmt.Errorf("unwire opencode config: %w", err)
	}
	if changed {
		report.Note("unwired %s", filepath.Join(projectDir, "opencode.json"))
	}
	return nil
}

type agentsTarget struct{}

var _ Target = agentsTarget{}

func (agentsTarget) Name() string { return "agents" }

func (agentsTarget) ProjectOnly() {}

func (agentsTarget) Present(base string) bool {
	if _, err := os.Stat(
		filepath.Join(base, "AGENTS.md"),
	); err != nil ||
		agents.IsProjectOnly(base) {
		return false
	}
	// Defer to opencode and codex, which also write and reverse the root AGENTS.md.
	return !opencodeTarget{}.Present(base) && !codexTarget{}.Present(base)
}

func (agentsTarget) Install(ctx Context) (Report, error) {
	var report Report
	if err := writeAgents(ctx, &report); err != nil {
		return report, err
	}
	noteSubagentsUnsupported(ctx, "agents", &report)
	return report, nil
}

func (agentsTarget) Uninstall(ctx UninstallContext) (Report, error) {
	var report Report
	if ctx.KeepSkills {
		return report, nil
	}
	if err := removeAgents(ctx.Base, &report); err != nil {
		return report, err
	}
	return report, nil
}
