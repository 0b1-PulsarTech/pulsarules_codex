package install

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/components"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hostversion"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/deps"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/selection"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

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
	choice.Languages = languages
	isBare := noteBare(cfg, shared.Index, languages, os.Stderr)
	ids, pulled := cmd.resolveIDs(shared.Index, choice, cfg)
	printDependencyPulls(os.Stdout, pulled)
	shared.MCPSettings, shared.GoModules = mcpConfig(cfg, facts)
	routerFilter := cmd.routerSkills(shared.Index, choice, ids, shared.MCPSettings, cmd.onDisk(cfg))
	shared = cfg.seed(shared)
	shared.IDs = ids
	subagents, skipped, err := resolveSubagents(cmd, shared.Index, ids, languages)
	if err != nil {
		return host.Context{}, err
	}
	printSkippedSubagents(os.Stdout, skipped)
	plan := cmd.dependencyPlan(shared.Index, cfg, ids, subagents, languages)
	printWarnings(os.Stderr, deps.Warnings(plan))
	shared.Subagents = subagents
	shared.Models = subagentModels(cfg, facts, cmd.env.UserConfigDir, os.Stderr)
	shared.RouterFilter = routerFilter
	shared.NoMCP, shared.NoRules, shared.KeepSkills = cmd.noMCP, cmd.noRules, cmd.keepSkills
	shared.Ignore = excludeInstalled(cmd, cfg).ignore
	shared.TrackerMCP, shared.Tracker = trackerConfig(cfg, facts)
	shared.FactInputs = facts.in
	if err = cmd.claudeLocal(&shared); err != nil {
		return host.Context{}, err
	}
	shared.NoHooks = cmd.noHooks
	shared.InstalledVersion = func(command string) string {
		return hostversion.Read(context.Background(), command)
	}
	shared.Languages = languages
	shared.PruneLanguages = isChosen || (isBare && prunesBare(cfg, shared.Index, facts, os.Stderr))
	shared.KeepUnserved = isBare && !shared.PruneLanguages
	return shared, nil
}

func (cfg installConfig) seed(shared host.Context) host.Context {
	shared.Base, shared.Global, shared.SettingsFile = cfg.absBase, cfg.global, cfg.settingsFile
	shared.ClaudeDir, shared.UserClaudeDir, shared.CodexDir =
		cfg.claudeDir, cfg.userClaudeDir, cfg.codexDir
	return shared
}

func (cmd *Command) applyComponents() error {
	listed := cmd.components
	if cmd.componentsGiven && listed == nil {
		listed = []string{}
	}
	set, err := components.Resolve(listed, cmd.droppedParts())
	if err != nil {
		return fmt.Errorf("%w: --components: %w", command.ErrUsage, err)
	}
	if set.Listed && !set.Skills && (cmd.all || cmd.routerOnly || cmd.skills != nil) {
		return fmt.Errorf(
			"%w: --all, --skills and --router-only need the skills component", command.ErrUsage,
		)
	}
	if set.Listed && !set.Subagents && (cmd.subagentsGiven || len(cmd.subagents) > 0) {
		return fmt.Errorf("%w: --subagents needs the subagents component", command.ErrUsage)
	}
	cmd.noHooks, cmd.noMCP, cmd.noSubagents = !set.Hooks, !set.MCP, !set.Subagents
	cmd.noGitHooks, cmd.noRules, cmd.keepSkills = !set.GitHooks, !set.Rules, !set.Skills
	return nil
}

func (cmd *Command) droppedParts() []string {
	var dropped []string
	for _, part := range []struct {
		name      string
		isDropped bool
	}{
		{"hooks", cmd.noHooks},
		{"mcp", cmd.noMCP},
		{"subagents", cmd.noSubagents},
		{"git-hooks", cmd.noGitHooks},
	} {
		if part.isDropped {
			dropped = append(dropped, part.name)
		}
	}
	return dropped
}

func (cmd *Command) onDisk(cfg installConfig) []string {
	return components.InstalledSkills(
		components.Dirs{Base: cfg.absBase, ClaudeDir: cfg.claudeDir, Global: cfg.global},
		cmd.targets(),
	)
}

func (cmd *Command) resolveIDs(
	idx *knowledge.Index, choice selection.Choice, cfg installConfig,
) (ids []string, pulled []selection.DependencyPull) {
	if cmd.keepSkills {
		return cmd.onDisk(cfg), nil
	}
	if !choice.All && !choice.RouterOnly {
		for _, id := range deps.Preloads(idx, cmd.subagents) {
			if !slices.Contains(choice.IDs, id) {
				choice.IDs = append(choice.IDs, id)
				pulled = append(
					pulled,
					selection.DependencyPull{Skill: id, RequiredBy: "a chosen subagent"},
				)
			}
		}
	}
	resolved, more := choice.Resolve(idx)
	return resolved, slices.Concat(pulled, more)
}

func (cmd *Command) dependencyPlan(
	idx *knowledge.Index, cfg installConfig, ids, subagents []string, languages detect.Set,
) deps.Plan {
	plan := deps.Plan{
		Index: idx, Selected: ids, Installed: cmd.onDisk(cfg), Languages: languages.Strings(),
		Subagents: subagents, Asked: cmd.skills, Hooks: !cmd.noHooks,
	}
	if cmd.keepSkills {
		plan.Selected = nil
	}
	return plan
}

func (cmd *Command) generatedOnDisk(idx *knowledge.Index, installed []string) []string {
	if cmd.components == nil {
		return nil
	}
	var kept []string
	for _, skill := range idx.Generated {
		if slices.Contains(installed, skill.ID) {
			kept = append(kept, skill.ID)
		}
	}
	return kept
}
