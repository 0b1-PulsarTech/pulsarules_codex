package guardcheck

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const UpdateFlag = "update-manifest"

var ErrEmbeddedManifest = errors.New("the embedded manifest is read-only: pass --root DIR")

func Collect(idx *knowledge.Index, rnd *render.Renderer, root string) (Manifest, error) {
	manifest := Manifest{}
	for _, skill := range idx.Skills {
		body, err := rnd.RenderSkill(idx, skill, nil)
		if err != nil {
			return nil, fmt.Errorf("render skill %q: %w", skill.ID, err)
		}
		manifest["skill/"+skill.ID] = Extract(body)
	}
	for _, agent := range idx.Subagents {
		body, err := rnd.RenderSubagent(idx, agent)
		if err != nil {
			return nil, fmt.Errorf("render subagent %q: %w", agent.ID, err)
		}
		manifest["subagent/"+agent.ID] = Extract(body)
	}
	if err := collectProfiles(manifest, idx, rnd, root); err != nil {
		return nil, err
	}
	return manifest, nil
}

func Check(root string, rnd *render.Renderer) func(*knowledge.Index) []string {
	return func(idx *knowledge.Index) []string {
		raw, err := knowledge.ReadManifest(root)
		if err != nil {
			return []string{fmt.Sprintf("guarantee manifest: %v", err)}
		}
		saved, err := Parse(string(raw))
		if err != nil {
			return []string{fmt.Sprintf("guarantee manifest: %v", err)}
		}
		current, err := Collect(idx, rnd, root)
		if err != nil {
			return []string{fmt.Sprintf("guarantee manifest: %v", err)}
		}
		problems := Lost(saved, current)
		if len(problems) > 0 {
			problems = append(
				problems, "run pulsarules_cli validate --"+UpdateFlag+" if the loss is on purpose",
			)
		}
		return problems
	}
}

func Update(root string, idx *knowledge.Index, rnd *render.Renderer) (err error) {
	const manifestMode = 0o600

	if root == "" {
		return ErrEmbeddedManifest
	}
	var manifest Manifest
	if manifest, err = Collect(idx, rnd, root); err != nil {
		return err
	}
	var confined *os.Root
	if confined, err = os.OpenRoot(root); err != nil {
		return fmt.Errorf("open %s: %w", root, err)
	}
	defer func() { err = errors.Join(err, confined.Close()) }()

	path := filepath.Join("knowledge", knowledge.ManifestFile)
	if err = confined.WriteFile(path, []byte(Format(manifest)), manifestMode); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
