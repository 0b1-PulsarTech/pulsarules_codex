package render

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRenderSkill_OneRuleForModuleLogger(t *testing.T) {
	t.Parallel()

	idx, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	rnd, err := NewRenderer(templates)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	const exemption = "bound once"
	banned := []string{"library-global", "global/ambient logger", "global logger inside"}
	exempting := map[string]bool{"domain-hygiene": false, "errors-logging": false}
	for _, skill := range idx.Skills {
		body, renderErr := rnd.RenderSkill(idx, skill, nil)
		if renderErr != nil {
			t.Fatalf("RenderSkill(%s): %v", skill.ID, renderErr)
		}
		for _, phrase := range banned {
			if strings.Contains(body, phrase) {
				t.Errorf("skill %s still bans a module logger: %q", skill.ID, phrase)
			}
		}
		if _, isListed := exempting[skill.ID]; isListed {
			exempting[skill.ID] = strings.Contains(body, exemption)
		}
	}
	for id, isExempt := range exempting {
		if !isExempt {
			t.Errorf("skill %s does not say a module logger bound once is accepted", id)
		}
	}
}
