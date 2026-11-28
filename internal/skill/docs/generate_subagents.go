package docs

import (
	"fmt"
	"path"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func GenerateSubagents(
	idx *knowledge.Index, rnd *render.Renderer, outDir string,
) ([]string, error) {
	var written []string
	for _, agent := range idx.SubagentsOrdered() {
		body, err := rnd.RenderSubagent(idx, agent)
		if err != nil {
			return nil, fmt.Errorf("render subagent %q: %w", agent.ID, err)
		}
		for _, host := range subagent.Hosts() {
			file, renderErr := subagent.Render(host, agent, body)
			if renderErr != nil {
				return nil, fmt.Errorf("render subagent %q for %s: %w", agent.ID, host, renderErr)
			}
			target := filepath.Join(outDir, "subagents", string(host), file.Name)
			if writeErr := writeFile(target, string(file.Body)); writeErr != nil {
				return nil, fmt.Errorf("write %q: %w", target, writeErr)
			}
			written = append(written, path.Join(string(host), file.Name))
		}
	}
	return written, nil
}
