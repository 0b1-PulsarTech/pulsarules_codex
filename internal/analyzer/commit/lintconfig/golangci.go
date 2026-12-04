package lintconfig

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/lintconfig/langconfig"
)

func golangciLists() [][]string {
	return [][]string{
		{"linters", "disable"},
		{"linters", "exclusions", "rules"},
		{"linters", "exclusions", "paths"},
		{"linters", "exclusions", "presets"},
		{"issues", "exclude"},
		{"issues", "exclude-rules"},
		{"issues", "exclude-dirs"},
		{"issues", "exclude-files"},
	}
}

func golangciWeakened(base, staged string) ([]string, error) {
	before, err := langconfig.DecodeMap(base)
	if err != nil {
		return nil, fmt.Errorf("decode base config: %w", err)
	}
	after, err := langconfig.DecodeMap(staged)
	if err != nil {
		return nil, fmt.Errorf("decode staged config: %w", err)
	}
	var added []string
	for _, keys := range golangciLists() {
		had := langconfig.EntriesAt(before, keys)
		for _, entry := range langconfig.EntriesAt(after, keys) {
			if !slices.Contains(had, entry) {
				added = append(added, fmt.Sprintf("%s: %s", strings.Join(keys, "."), entry))
			}
		}
	}
	return append(added, golangciNarrowed(before, after)...), nil
}
