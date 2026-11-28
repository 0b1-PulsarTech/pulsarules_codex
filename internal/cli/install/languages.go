package install

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func resolveLanguages(cfg installConfig, override []string) (detect.Set, error) {
	if cfg.global {
		return globalLanguages(override)
	}
	languages, err := detect.Resolve(cfg.absBase, override)
	if err != nil {
		return detect.Set{}, fmt.Errorf("resolve project languages: %w", err)
	}
	if languages.Empty() {
		// An empty set installs every skill, not none.
		_, _ = fmt.Fprintf(os.Stderr,
			"warning: no project language detected in %q; installing every skill "+
				"regardless of language. Pass --languages to say which apply.\n", cfg.absBase)
	}
	return languages, nil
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
