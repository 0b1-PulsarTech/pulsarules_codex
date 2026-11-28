package subagent

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func claudeModel(tier knowledge.SubagentTier) (string, error) {
	model, ok := map[knowledge.SubagentTier]string{
		knowledge.TierFast:     "haiku",
		knowledge.TierStandard: "sonnet",
		knowledge.TierDeep:     "opus",
	}[tier]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownTier, tier)
	}
	return model, nil
}

func codexEffort(tier knowledge.SubagentTier) (string, error) {
	effort, ok := map[knowledge.SubagentTier]string{
		knowledge.TierFast:     "low",
		knowledge.TierStandard: "medium",
		knowledge.TierDeep:     "high",
	}[tier]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownTier, tier)
	}
	return effort, nil
}
