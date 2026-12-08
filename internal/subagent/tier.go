package subagent

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type TierModels map[knowledge.SubagentTier]string

type Models map[Host]TierModels

func ModelHosts() []Host {
	return []Host{HostAntigravity, HostClaude}
}

func (models Models) Validate() error {
	for host, tiers := range models {
		if !slices.Contains(ModelHosts(), host) {
			return fmt.Errorf("%w: %q has no model key", ErrUnknownHost, host)
		}
		for tier, model := range tiers {
			if _, err := claudeModel(tier); err != nil {
				return err
			}
			if strings.TrimSpace(model) == "" {
				return fmt.Errorf("%w: %s %s", ErrEmptyModel, host, tier)
			}
		}
	}
	return nil
}

func (models Models) Trimmed() Models {
	trimmed := make(Models, len(models))
	for host, tiers := range models {
		trimmed[host] = TierModels{}
		for tier, model := range tiers {
			trimmed[host][tier] = strings.TrimSpace(model)
		}
	}
	return trimmed
}

func byTier(table map[knowledge.SubagentTier]string, tier knowledge.SubagentTier) (string, error) {
	value, ok := table[tier]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownTier, tier)
	}
	return value, nil
}

func claudeModel(tier knowledge.SubagentTier) (string, error) {
	return byTier(map[knowledge.SubagentTier]string{
		knowledge.TierFast:     "haiku",
		knowledge.TierStandard: "sonnet",
		knowledge.TierDeep:     "opus",
	}, tier)
}

func claudeEffort(tier knowledge.SubagentTier) (string, error) {
	return byTier(map[knowledge.SubagentTier]string{
		// Haiku takes no effort level, so the fast tier keeps the session default.
		knowledge.TierFast:     "",
		knowledge.TierStandard: "medium",
		knowledge.TierDeep:     "high",
	}, tier)
}

func codexEffort(tier knowledge.SubagentTier) (string, error) {
	return byTier(map[knowledge.SubagentTier]string{
		knowledge.TierFast:     "low",
		knowledge.TierStandard: "medium",
		knowledge.TierDeep:     "high",
	}, tier)
}
