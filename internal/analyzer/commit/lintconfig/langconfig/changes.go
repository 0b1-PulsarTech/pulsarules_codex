package langconfig

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func addedAt(before, after map[string]any, prefix string, lists [][]string) []string {
	var added []string
	for _, keys := range lists {
		had := EntriesAt(before, keys)
		for _, entry := range EntriesAt(after, keys) {
			if !slices.Contains(had, entry) {
				added = append(
					added,
					fmt.Sprintf("%s%s: %s", prefix, strings.Join(keys, "."), entry),
				)
			}
		}
	}
	return added
}

func removedAt(before, after map[string]any, prefix string, lists [][]string) []string {
	entries := addedAt(after, before, prefix, lists)
	removed := make([]string, 0, len(entries))
	for _, entry := range entries {
		key, value, _ := strings.Cut(entry, ": ")
		removed = append(removed, key+": removed "+value)
	}
	return removed
}

func weakerSeverity(order []string, was, now string) string {
	rank := slices.Index(order, now)
	switch oldRank := slices.Index(order, was); {
	case rank < 0 || now == was:
		return ""
	case rank == 0:
		return "sets severity " + now
	case oldRank >= 0 && rank < oldRank:
		return fmt.Sprintf("downgrades severity from %s to %s", was, now)
	case oldRank < 0 && rank < len(order)-1:
		return "overrides severity to " + now
	}
	return ""
}

func tableAt(doc map[string]any, keys ...string) map[string]any {
	var node any = doc
	for _, key := range keys {
		table, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = table[key]
	}
	table, _ := node.(map[string]any)
	return table
}

func severityChanges(order []string, before, after map[string]any, label string) []string {
	var changed []string
	for _, key := range slices.Sorted(maps.Keys(after)) {
		was := ""
		if before[key] != nil {
			was = fmt.Sprint(before[key])
		}
		if reason := weakerSeverity(order, was, fmt.Sprint(after[key])); reason != "" {
			changed = append(changed, fmt.Sprintf("%s.%s: %s", label, key, reason))
		}
	}
	return changed
}

type flagVerb string

const (
	turnedOff flagVerb = "turned off"
	turnedOn  flagVerb = "turned on"
)

func flagChanges(
	before, after map[string]any,
	label string,
	verb flagVerb,
	flags []string,
) []string {
	bad := verb == turnedOn
	var changed []string
	for _, flag := range flags {
		now, isSet := after[flag].(bool)
		was, wasSet := before[flag].(bool)
		if isSet && now == bad && (!wasSet || was != bad) {
			changed = append(changed, fmt.Sprintf("%s.%s: %s", label, flag, verb))
		}
	}
	return changed
}

func decodePair(
	decode func(string) (map[string]any, error), before, after string,
) (old, now map[string]any, err error) {
	if old, err = decode(before); err != nil {
		return nil, nil, fmt.Errorf("decode base config: %w", err)
	}
	if now, err = decode(after); err != nil {
		return nil, nil, fmt.Errorf("decode staged config: %w", err)
	}
	return old, now, nil
}
