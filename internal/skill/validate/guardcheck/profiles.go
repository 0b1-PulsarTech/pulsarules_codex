package guardcheck

import (
	"fmt"
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func collectProfiles(
	manifest Manifest, idx *knowledge.Index, rnd *render.Renderer, root string,
) error {
	for _, profile := range idx.Profiles {
		fresh, _, err := knowledge.Load(root)
		if err != nil {
			return fmt.Errorf("load knowledge for profile %q: %w", profile.ID, err)
		}
		if err = fresh.ApplyProfiles([]string{profile.ID}); err != nil {
			return fmt.Errorf("apply profile %q: %w", profile.ID, err)
		}
		for _, skillID := range slices.Sorted(maps.Keys(profile.Overrides)) {
			index := slices.IndexFunc(fresh.Skills, func(skill knowledge.Skill) bool {
				return skill.ID == skillID
			})
			if index < 0 {
				return fmt.Errorf("profile %q: skill %q is missing", profile.ID, skillID)
			}
			body, renderErr := rnd.RenderSkill(fresh, fresh.Skills[index], nil)
			if renderErr != nil {
				return fmt.Errorf("render skill %q under %q: %w", skillID, profile.ID, renderErr)
			}
			manifest["skill/"+skillID+"@"+profile.ID] = Extract(body)
		}
	}
	return nil
}
