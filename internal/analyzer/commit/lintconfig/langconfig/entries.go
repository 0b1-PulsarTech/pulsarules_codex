package langconfig

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

func DecodeMap(text string) (map[string]any, error) {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	return doc, nil
}

func EntriesAt(doc map[string]any, keys []string) []string {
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
