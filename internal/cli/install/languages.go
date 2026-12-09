package install

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func resolveLanguages(
	cfg installConfig,
	facts installFacts,
) (set detect.Set, isChosen bool, err error) {
	if cfg.global {
		// A global install shares ~/.claude/skills with other projects, so it never prunes.
		set, err = globalLanguages(facts.override)
		return set, false, err
	}
	var languages projectfacts.Languages
	languages, err = facts.res.Languages()
	if err != nil {
		return detect.Set{}, false, fmt.Errorf("resolve project languages: %w", err)
	}
	if err = migrateLegacyLanguages(cfg.absBase, languages, os.Stdout, os.Stderr); err != nil {
		return detect.Set{}, false, err
	}
	switch {
	case languages.NeutralOnly && cfg.isAll:
		_, _ = fmt.Fprintf(os.Stderr,
			"note: %q finds no language a skill targets; installing the language-neutral "+
				"skills only. Pass --languages to add language skills.\n", cfg.absBase)
	case languages.NeutralOnly:
	case languages.Set.Empty():
		// An empty set installs every skill, not none.
		_, _ = fmt.Fprintf(os.Stderr,
			"warning: no project language detected in %q; installing every skill "+
				"regardless of language. Pass --languages to say which apply.\n", cfg.absBase)
	}
	return languages.Set, languages.Origin != projectfacts.OriginDetected, nil
}

func isNeutralOnly(cfg installConfig, facts installFacts) bool {
	if cfg.global {
		return false
	}
	languages, err := facts.res.Languages()
	return err == nil && languages.NeutralOnly
}

func globalLanguages(override []string) (detect.Set, error) {
	if override == nil {
		// A global install belongs to no project: nothing is scanned under the home directory.
		return detect.NewSet(detect.All()...), nil
	}
	set, err := detect.ParseNames(override)
	if err != nil {
		return detect.Set{}, fmt.Errorf("parse language override: %w", err)
	}
	return set, nil
}

func resolveSubagents(
	cmd *Command,
	idx *knowledge.Index,
	skillIDs []string,
	languages detect.Set,
) (picked, skipped []string, err error) {
	given := cmd.subagentsGiven || len(cmd.subagents) > 0
	if cmd.noSubagents && given {
		return nil, nil, fmt.Errorf("%w: --subagents and --no-subagents conflict", command.ErrUsage)
	}
	if given && len(cmd.subagents) == 0 {
		return nil, nil, fmt.Errorf("%w: --subagents needs at least one id", command.ErrUsage)
	}
	switch {
	case cmd.noSubagents:
		return nil, nil, nil
	case len(cmd.subagents) > 0:
		return explicitSubagents(idx, cmd.subagents)
	case cmd.routerOnly:
		return nil, nil, nil
	}
	for _, agent := range idx.SubagentsOrdered() {
		if !fitsLanguages(agent, languages) {
			continue
		}
		missing := slices.DeleteFunc(slices.Clone(agent.PreloadSkills), func(id string) bool {
			return slices.Contains(skillIDs, id)
		})
		if len(missing) > 0 {
			skipped = append(skipped, fmt.Sprintf(
				"skipped subagent %s: needs skills %s", agent.ID, strings.Join(missing, ", "),
			))
			continue
		}
		picked = append(picked, agent.ID)
	}
	return picked, skipped, nil
}

func explicitSubagents(idx *knowledge.Index, ids []string) (picked, skipped []string, err error) {
	for _, id := range ids {
		if !idx.SubagentExists(id) {
			return nil, nil, fmt.Errorf(
				"%w: unknown subagent %q",
				command.ErrUsage,
				printable.Line(id),
			)
		}
	}
	return ordered.Dedupe(ids), nil, nil
}

func fitsLanguages(agent knowledge.Subagent, languages detect.Set) bool {
	// Like a skill, an agent with no languages is neutral and fits every project.
	return len(agent.Languages) == 0 || languages.Empty() ||
		slices.ContainsFunc(agent.Languages, func(own string) bool {
			return slices.Contains(languages.Strings(), own)
		})
}

func migrateLegacyLanguages(
	root string, languages projectfacts.Languages, out, warn io.Writer,
) error {
	legacy, found, err := detect.LoadConfig(root)
	if err != nil {
		// An unreadable cache holds nothing to carry over, but it must still go.
		_, _ = fmt.Fprintf(warn, "ignoring legacy %s: %s\n",
			detect.ConfigFileName, printable.Line(err.Error()))
	}
	if found && hintsLegacy(legacy, languages) {
		_, _ = fmt.Fprintf(out, "add to .pulsarules.yaml: languages: [%s]\n",
			strings.Join(legacy.Strings(), ", "))
	}
	if _, err = detect.RemoveConfig(root); err != nil {
		return fmt.Errorf("remove legacy language config: %w", err)
	}
	return nil
}

func hintsLegacy(legacy detect.Set, languages projectfacts.Languages) bool {
	// An empty list is rejected by the yaml validation, and a config key already decides.
	if legacy.Empty() || languages.Origin == projectfacts.OriginConfig {
		return false
	}
	return !slices.Equal(legacy.Strings(), languages.Plain.Strings())
}

func (cmd *Command) claudeLocal(shared *host.Context) error {
	client, claudeJSON, err := cmd.env.LocalClaude()
	if err != nil {
		return err
	}
	shared.ClaudeJSON = claudeJSON
	// An absent command leaves the port nil, which keeps the project .mcp.json path.
	if client.Path != "" {
		shared.Claude = client
	}
	return nil
}
