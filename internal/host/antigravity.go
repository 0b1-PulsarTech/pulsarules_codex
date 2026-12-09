package host

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agentfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/antigravity"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/install"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/digest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

type antigravityTarget struct{}

var _ Target = antigravityTarget{}

func (antigravityTarget) Name() string { return "antigravity" }

func (antigravityTarget) Present(base string) bool {
	// The skills directory is the codex root too, so only our own two files mark a project.
	for _, rel := range []string{antigravity.RulesSubdir, antigravity.MCPFile} {
		if _, err := os.Stat(filepath.Join(base, antigravity.ProjectDir, rel)); err == nil {
			return true
		}
	}
	return false
}

func (antigravityTarget) Install(ctx Context) (Report, error) {
	var report Report
	scope := antigravity.Scope{Base: ctx.Base, Global: ctx.Global}
	if err := installSkills(ctx, scope.Skills(), &report); err != nil {
		return report, err
	}
	if !ctx.NoMCP {
		if err := wireAntigravityMCP(ctx, scope, &report); err != nil {
			return report, err
		}
	}
	if err := writeAntigravityRule(ctx, scope, &report); err != nil {
		return report, err
	}
	agentsDir := agentfile.Dir(scope.Root())
	if err := installSubagents(ctx, subagent.HostAntigravity, agentsDir, &report); err != nil {
		return report, err
	}
	if ctx.NoHooks {
		return report, nil
	}
	sub, err := install.Antigravity(ctx.Templates, scope, ctx.Ignore)
	report.Merge(sub)
	if err != nil {
		return report, fmt.Errorf("install hooks: %w", err)
	}
	return report, nil
}

func wireAntigravityMCP(ctx Context, scope antigravity.Scope, report *Report) error {
	plan := mcp.Resolve(ctx.MCPRequest())
	warnMCPPlan(plan, report)
	if err := navigationSkills(ctx, scope.Skills(), report); err != nil {
		return fmt.Errorf("generate navigation skills: %w", err)
	}
	wired, clashed, err := antigravity.WriteMCP(scope, plan.Servers, ctx.Ignore)
	if err != nil {
		if warnUnparseable(report, err) {
			return nil
		}
		return fmt.Errorf("write mcp: %w", err)
	}
	for _, name := range clashed {
		report.Warn("%s already defines %s; left that server alone", scope.MCP(), name)
	}
	if len(wired) > 0 {
		report.Note("wired MCP servers (%s) into %s", strings.Join(wired, ", "), scope.MCP())
	}
	return nil
}

func writeAntigravityRule(ctx Context, scope antigravity.Scope, report *Report) error {
	contractText, err := contract.Session(ctx.Templates)
	if err != nil {
		return fmt.Errorf("routing contract: %w", err)
	}
	digestText, err := digest.ForSkills(ctx.Index, digestSelection(ctx), digest.FileBudget)
	if err != nil {
		return fmt.Errorf("rules digest: %w", err)
	}
	body := antigravity.PointerBody(contractText, digestText)
	outcome, ledger, err := antigravity.WriteRule(scope, body)
	report.Merge(ledger.Report())
	if err != nil {
		return fmt.Errorf("write antigravity rule: %w", err)
	}
	report.Merge(outcome.ReportWrite(scope.Rule(), "wrote %s"))
	return nil
}

func (antigravityTarget) Uninstall(ctx UninstallContext) (Report, error) {
	var report Report
	scope := antigravity.Scope{Base: ctx.Base, Global: ctx.Global}
	if !ctx.KeepSkills {
		// Every remover runs: each one is idempotent and a later one is no less owed.
		errs := []error{
			removeAntigravityRule(scope, &report),
			agentfile.Remove(ctx.Index, agentfile.Dir(scope.Root()), &report),
		}
		// Project scope puts both targets' skills in .agents/skills; the last one out removes them.
		if ctx.Global || !(codexTarget{}).Present(ctx.Base) {
			errs = append(errs, removeSkills(scope.Skills(), &report))
		}
		if err := errors.Join(errs...); err != nil {
			return report, err
		}
	}
	if err := unwireAntigravityMCP(scope, &report); err != nil {
		return report, err
	}
	sub, err := install.UninstallAntigravity(scope)
	report.Merge(sub)
	if err != nil {
		return report, fmt.Errorf("uninstall hooks: %w", err)
	}
	releaseGoWork(ctx, &report)
	return report, removeEmptyAntigravityDirs(scope)
}

func removeAntigravityRule(scope antigravity.Scope, report *Report) error {
	outcome, ledger, err := antigravity.RemoveRule(scope)
	report.Merge(ledger.Report())
	if err != nil {
		return fmt.Errorf("remove antigravity rule: %w", err)
	}
	if outcome == ownedfile.Removed {
		report.Note("removed %s", scope.Rule())
	}
	return nil
}

func unwireAntigravityMCP(scope antigravity.Scope, report *Report) error {
	changed, err := antigravity.RemoveMCP(scope)
	if err != nil {
		if warnUnparseable(report, err) {
			return nil
		}
		return fmt.Errorf("remove mcp: %w", err)
	}
	if changed {
		report.Note("unwired MCP servers from %s", scope.MCP())
	}
	return nil
}

func removeEmptyAntigravityDirs(scope antigravity.Scope) error {
	dirs := []string{filepath.Dir(scope.Rule()), scope.Skills()}
	// ~/.gemini and ~/.gemini/config belong to the user's agent, never to this install.
	if !scope.Global {
		dirs = append(dirs, scope.Root())
	}
	for _, dir := range dirs {
		if err := disk.RemoveEmptyDir(dir); err != nil {
			return fmt.Errorf("remove empty antigravity dir: %w", err)
		}
	}
	return nil
}

func digestSelection(ctx Context) digest.Selection {
	return digest.Selection{IDs: ctx.IDs, First: ctx.Languages.Strings()}
}
