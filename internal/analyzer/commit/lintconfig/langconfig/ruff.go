package langconfig

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

func ruffWeakened(base, before, after string) (weakened, narrow []string, err error) {
	var old, now map[string]any
	if _, err = toml.Decode(before, &old); err != nil {
		return nil, nil, fmt.Errorf("decode base config: %w", err)
	}
	if _, err = toml.Decode(after, &now); err != nil {
		return nil, nil, fmt.Errorf("decode staged config: %w", err)
	}
	prefix := ""
	if base == "pyproject.toml" {
		prefix = "tool.ruff."
		old, now = tableAt(old, "tool", "ruff"), tableAt(now, "tool", "ruff")
	}
	lists := [][]string{
		{"exclude"},
		{"extend-exclude"},
		{"ignore"},
		{"extend-ignore"},
		{"lint", "exclude"},
		{"lint", "ignore"},
		{"lint", "extend-ignore"},
	}
	weakened = addedAt(old, now, prefix, lists)
	for _, keys := range [][]string{{"per-file-ignores"}, {"lint", "per-file-ignores"}} {
		weakened = append(weakened, perFileAdded(old, now, prefix, keys)...)
	}
	narrow = removedAt(old, now, prefix, [][]string{{"select"}, {"lint", "select"}})
	slices.Sort(weakened)
	slices.Sort(narrow)
	return weakened, narrow, nil
}

func perFileAdded(before, after map[string]any, prefix string, keys []string) []string {
	had := perFilePairs(before, keys)
	var added []string
	for _, pair := range perFilePairs(after, keys) {
		if !slices.Contains(had, pair) {
			added = append(added, fmt.Sprintf("%s%s: %s", prefix, strings.Join(keys, "."), pair))
		}
	}
	return added
}

func perFilePairs(doc map[string]any, keys []string) []string {
	var pairs []string
	table := tableAt(doc, keys...)
	for _, path := range slices.Sorted(maps.Keys(table)) {
		codes, _ := table[path].([]any)
		for _, code := range codes {
			pairs = append(pairs, fmt.Sprintf("%q: %q", path, code))
		}
	}
	return pairs
}
