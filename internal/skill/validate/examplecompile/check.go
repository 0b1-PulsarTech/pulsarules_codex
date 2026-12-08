package examplecompile

import (
	"fmt"
	"os"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Check(opts Options) validate.Check {
	return func(idx *knowledge.Index) []string {
		if opts.Scratch == "" {
			dir, err := os.MkdirTemp("", "examplecompile-")
			if err != nil {
				return []string{fmt.Sprintf("examples: scratch dir: %v", err)}
			}
			defer func() { _ = os.RemoveAll(dir) }()
			opts.Scratch = dir
		}
		return Run(opts, Collect(idx))
	}
}

func Collect(idx *knowledge.Index) []Example {
	var found []Example
	add := func(kind knowledge.Kind, id, path string) {
		found = append(found, Extract(idx.Body(kind, id), func(line int) string {
			if origin := idx.Position(kind, id, line); strings.Contains(origin, ":") {
				return origin
			}
			if path == "" {
				return fmt.Sprintf("%s %q line %d", kind, id, line+idx.BodyOffset(kind, id))
			}
			return fmt.Sprintf("knowledge/standards/%s:%d", path, line+idx.BodyOffset(kind, id))
		})...)
	}
	for _, pattern := range idx.Patterns {
		add(knowledge.KindPattern, pattern.ID, pattern.Path)
	}
	for _, rule := range idx.Rules {
		add(knowledge.KindRule, rule.ID, rule.Path)
	}
	return found
}
