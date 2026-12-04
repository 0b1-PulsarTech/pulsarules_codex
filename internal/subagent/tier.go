package subagent

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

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
