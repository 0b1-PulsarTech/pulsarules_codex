package host

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/antigravity"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func wireClaudeMCP(ctx Context, skillsDir string, report *Report) error {
	plan := mcp.Resolve(ctx.MCPRequest())
	wired, err := writeMCPServers(ctx, plan, report)
	if err != nil {
		return fmt.Errorf("write mcp: %w", err)
	}
	warnMCPPlan(plan, report)
	if err = navigationSkills(ctx, skillsDir, report); err != nil {
		return fmt.Errorf("generate navigation skills: %w", err)
	}
	if len(wired) > 0 {
		report.Note(
			"wired MCP servers (%s) into %s",
			strings.Join(wired, ", "), filepath.Join(ctx.Base, ".mcp.json"),
		)
	}
	return wireTrackerMCP(ctx, report)
}

func warnMCPPlan(plan mcpserver.Plan, report *Report) {
	for _, name := range plan.Skipped {
		// The gopls warning in noGoplsWarning carries richer install guidance, and a
		// below-floor server has its own finding below.
		if name == "gopls" || belowFloor(plan, name) {
			continue
		}
		install := mcpserver.InstallFor(name)
		if install != "" {
			install = " (install: " + install + ")"
		}
		report.Warn("%s not on PATH; skipping its MCP server%s", name, install)
	}
	for _, finding := range plan.Findings {
		report.Warn("%s", finding.Message())
	}
	for _, warning := range plan.Warnings {
		report.Warn("%s", warning)
	}
}

func belowFloor(plan mcpserver.Plan, name string) bool {
	return slices.ContainsFunc(plan.Findings, func(finding mcpserver.Finding) bool {
		return finding.Name == name && finding.Status == mcpserver.StatusBelowFloor
	})
}

func releaseGoWork(ctx UninstallContext, report *Report) {
	codexDir, _, _ := codexPaths(codexScope{ctx.Base, ctx.CodexDir, ctx.Global})
	configs := []string{
		filepath.Join(ctx.Base, ".mcp.json"), filepath.Join(codexDir, codex.ConfigFile),
		antigravity.Scope{Base: ctx.Base, Global: ctx.Global}.MCP(),
	}
	if err := mcp.ReleaseGoWork(ctx.Base, configs...); err != nil {
		report.Warn("could not remove the generated go.work: %v", err)
	}
}

func writeMCPServers(ctx Context, plan mcpserver.Plan, report *Report) (wired []string, err error) {
	if !ctx.Global {
		var clashed []string
		wired, clashed, err = mcp.Write(ctx.Base, plan.Servers, ctx.Ignore)
		for _, name := range clashed {
			report.Warn("%s already defines %s; left that server alone",
				filepath.Join(ctx.Base, ".mcp.json"), name)
		}
		return wired, err
	}
	// Claude reads user-level servers from ~/.claude.json, which Claude itself rewrites;
	// a file of ours there would race it, so the user adds the server with Claude's own command.
	for _, srv := range plan.Servers {
		report.Note(
			"add the %s MCP server for every project with: claude mcp add --scope user %s -- %s",
			srv.Name, srv.Name, strings.Join(append([]string{srv.Command}, srv.Args...), " "),
		)
	}
	return nil, nil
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

func generateSkill(ctx Context, skill knowledge.Skill, dest string, report *Report) error {
	reference, err := mcp.Reference(skill)
	if err != nil {
		return fmt.Errorf("get %s reference: %w", skill.ID, err)
	}
	backedUp, genErr := mcp.GenerateSkill(ctx.Templates, skill, reference, dest, ctx.Ignore)
	// Backed-up foreign files must reach the report, or a hand-written skill is renamed silently.
	report.Merge(ownedfile.Ledger{BackedUp: backedUp}.Report())
	if genErr != nil {
		return fmt.Errorf("generate %s skill: %w", skill.ID, genErr)
	}
	return nil
}

func navigationSkills(ctx Context, dest string, report *Report) error {
	planned, missing := mcp.Planned(ctx.Index, ctx.Languages, wiredLanguages(ctx))
	for _, skill := range missing {
		// Any other missing binary is already warned about with its MCP server.
		if skill.Binary == mcp.GoplsBinary && !mcp.OnPath(mcp.GoplsBinary) {
			report.Warn("%s", noGoplsWarning())
		}
	}
	for _, skill := range planned {
		if err := generateSkill(ctx, skill, dest, report); err != nil {
			return err
		}
	}
	return vendoredSkills(ctx, dest, report)
}

func warnMissingMCP(ctx Context, skillsDir string, report *Report) {
	// A user-level install has no project whose configuration could be missing a server.
	if ctx.Global {
		return
	}
	ids := ordered.Dedupe(slices.Concat(ctx.IDs, mcp.GeneratedIDs(ctx.Index)))
	claude := projectfacts.New(ctx.FactInputs).MCP().For(projectfacts.HostClaude)
	for _, line := range mcp.MissingWarnings(mcp.Uses(skillsDir, ids), claude.Has) {
		report.Warn("%s", line)
	}
}

func wireTrackerMCP(ctx Context, report *Report) error {
	// The opt-in lives in a project file, so a user-level install has nothing to read it from.
	if !ctx.TrackerMCP || ctx.Global {
		return nil
	}
	names := ctx.Tracker.Resolved()
	for _, name := range mcp.UnsetTrackerEnv(names) {
		report.Warn("%s is not set; the %s MCP server will not connect", name, names.Server)
	}
	added, err := mcp.WriteTracker(ctx.Base, names, ctx.Ignore)
	if err != nil {
		return fmt.Errorf("write tracker mcp: %w", err)
	}
	if added {
		report.Note(
			"wired the %s MCP server into %s; set %s and %s in your environment",
			names.Server,
			filepath.Join(ctx.Base, ".mcp.json"),
			names.URLEnv,
			names.TokenEnv,
		)
	}
	return nil
}
