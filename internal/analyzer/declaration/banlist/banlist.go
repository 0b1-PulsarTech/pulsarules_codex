package banlist

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Entry struct {
	Name    string
	Message string
	Allow   pass.Globs
	Files   pass.Globs
}

func (entry Entry) Allows(path string) bool {
	return entry.Allow.Match(path) || len(entry.Files) > 0 && !entry.Files.Match(path)
}

func Decode(raw any, nameKey string) (entries []Entry, problem string) {
	items, ok := listOf(raw)
	if !ok {
		return nil, "want a list of names or of {" + nameKey + ", message, allow, files} maps"
	}
	var problems []string
	for idx, item := range items {
		entry, itemProblem := decodeItem(item, nameKey)
		if itemProblem != "" {
			problems = append(problems, fmt.Sprintf("entry %d: %s", idx, itemProblem))
			continue
		}
		entries = append(entries, entry)
	}
	return entries, strings.Join(problems, "; ")
}

func listOf(raw any) ([]any, bool) {
	switch typed := raw.(type) {
	case nil:
		return nil, true
	case string:
		return TextItems(typed), true
	case []string:
		return slices.Collect(func(yield func(any) bool) {
			for _, text := range typed {
				if !yield(text) {
					return
				}
			}
		}), true
	case []any:
		return typed, true
	case []map[string]any:
		return slices.Collect(func(yield func(any) bool) {
			for _, item := range typed {
				if !yield(item) {
					return
				}
			}
		}), true
	}
	return nil, false
}

func TextItems(text string) []any {
	var items []any
	for part := range strings.SplitSeq(text, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}

func decodeItem(item any, nameKey string) (Entry, string) {
	switch typed := item.(type) {
	case string:
		name := strings.TrimSpace(typed)
		if name == "" {
			return Entry{}, "empty " + nameKey
		}
		return Entry{Name: name}, ""
	case map[string]any:
		return decodeMap(typed, nameKey)
	}
	return Entry{}, "want a text or a map"
}

func decodeMap(item map[string]any, nameKey string) (Entry, string) {
	const (
		keyMessage = "message"
		keyAllow   = "allow"
		keyFiles   = "files"
	)
	for key := range item {
		if !slices.Contains([]string{nameKey, keyMessage, keyAllow, keyFiles}, key) {
			return Entry{}, fmt.Sprintf("unknown key %q", key)
		}
	}
	name, _ := item[nameKey].(string)
	if strings.TrimSpace(name) == "" {
		return Entry{}, "missing " + nameKey
	}
	message, _ := item[keyMessage].(string)
	allow, problems := pass.ParamSet{keyAllow: item[keyAllow]}.Globs(keyAllow)
	files, fileProblems := pass.ParamSet{keyFiles: item[keyFiles]}.Globs(keyFiles)
	entry := Entry{Name: strings.TrimSpace(name), Message: message, Allow: allow, Files: files}
	return entry, strings.Join(append(problems, fileProblems...), "; ")
}

func IsWithin(path, root string, lang language.ID) bool {
	separator := "/"
	if lang == language.Python {
		separator = "."
	}
	return path == root || strings.HasPrefix(path, root+separator)
}
