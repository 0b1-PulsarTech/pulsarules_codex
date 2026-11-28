package lintconfig

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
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
	before, err := decodeMap(base)
	if err != nil {
		return nil, fmt.Errorf("decode base config: %w", err)
	}
	after, err := decodeMap(staged)
	if err != nil {
		return nil, fmt.Errorf("decode staged config: %w", err)
	}
	var added []string
	for _, keys := range golangciLists() {
		had := entriesAt(before, keys)
		for _, entry := range entriesAt(after, keys) {
			if !slices.Contains(had, entry) {
				added = append(added, fmt.Sprintf("%s: %s", strings.Join(keys, "."), entry))
			}
		}
	}
	return append(added, golangciNarrowed(before, after)...), nil
}

func decodeMap(text string) (map[string]any, error) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	return doc, nil
}

func entriesAt(doc map[string]any, keys []string) []string {
	var node any = doc
	for _, key := range keys {
		table, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = table[key]
	}
	list, ok := node.([]any)
	if !ok {
		return nil
	}
	entries := make([]string, 0, len(list))
	for _, item := range list {
		entries = append(entries, canonical(item))
	}
	return entries
}

func canonical(item any) string {
	encoded, err := json.Marshal(item)
	if err != nil {
		return fmt.Sprint(item)
	}
	return string(encoded)
}
