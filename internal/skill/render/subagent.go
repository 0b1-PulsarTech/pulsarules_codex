package render

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type subagentDoc struct {
	Body   string
	Merged []mergedSection
}

func (renderer *Renderer) RenderSubagent(
	idx *knowledge.Index, agent knowledge.Subagent,
) (string, error) {
	sources, err := mergeSources(renderer.parser, idx, composition{
		owner: fmt.Sprintf("subagent %q", agent.ID),
		rules: agent.ComposeRules, patterns: agent.ComposePatterns,
	})
	if err != nil {
		return "", err
	}
	keep := agent.Sections
	if len(keep) == 0 {
		keep = []string{"must", "forbidden"}
	}
	for _, src := range sources {
		maps.DeleteFunc(
			src.sections,
			func(key, _ string) bool { return !slices.Contains(keep, key) },
		)
	}
	doc := subagentDoc{
		Body:   strings.TrimSpace(idx.Body(knowledge.KindSubagent, agent.ID)),
		Merged: mergeSections(sources),
	}
	var buf bytes.Buffer
	if execErr := renderer.base.ExecuteTemplate(&buf, "SUBAGENT.tmpl", doc); execErr != nil {
		return "", fmt.Errorf("render subagent %q: %w", agent.ID, execErr)
	}
	return buf.String(), nil
}
