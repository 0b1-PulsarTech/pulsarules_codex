package lintconfig

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/lintconfig/langconfig"
)

func golangciEnableLists() [][]string {
	return [][]string{{"linters", "enable"}, {"formatters", "enable"}}
}

func defaultRank(name string) (int, bool) {
	rank := slices.Index([]string{"none", "fast", "standard", "all"}, name)
	return rank, rank >= 0
}

func golangciNarrowed(before, after map[string]any) []string {
	var narrowed []string
	for _, keys := range golangciEnableLists() {
		now := langconfig.EntriesAt(after, keys)
		for _, entry := range langconfig.EntriesAt(before, keys) {
			if !slices.Contains(now, entry) {
				narrowed = append(
					narrowed,
					fmt.Sprintf("%s: removed %s", strings.Join(keys, "."), entry),
				)
			}
		}
	}
	return append(narrowed, defaultLowered(before, after)...)
}

func defaultLowered(before, after map[string]any) []string {
	var lowered []string
	oldName, newName := scalarAt(before, "default"), scalarAt(after, "default")
	if oldName == "" {
		oldName = "standard"
	}
	if newName == "" {
		newName = "standard"
	}
	oldRank, isOldKnown := defaultRank(oldName)
	newRank, isNewKnown := defaultRank(newName)
	if isOldKnown && isNewKnown && newRank < oldRank {
		lowered = append(
			lowered,
			fmt.Sprintf("linters.default: moved from %s to %s", oldName, newName),
		)
	}
	if scalarAt(before, "enable-all") == "true" && scalarAt(after, "enable-all") != "true" {
		lowered = append(lowered, "linters.enable-all: moved from true to false")
	}
	return append(lowered, turnedOn(before, after)...)
}

func turnedOn(before, after map[string]any) []string {
	var found []string
	for _, key := range []string{"disable-all", "fast"} {
		if scalarAt(before, key) != "true" && scalarAt(after, key) == "true" {
			found = append(found, "linters."+key+": turned on")
		}
	}
	return found
}

func scalarAt(doc map[string]any, key string) string {
	table, ok := doc["linters"].(map[string]any)
	if !ok {
		return ""
	}
	value, ok := table[key]
	if !ok {
		return ""
	}
	return fmt.Sprint(value)
}
