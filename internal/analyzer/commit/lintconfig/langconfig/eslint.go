package langconfig

import (
	"fmt"
	"slices"
	"strings"
)

func eslintLegacyWeakened(before, after string) (weakened, narrow []string, err error) {
	var old, now map[string]any
	if old, now, err = decodePair(decodeESLint, before, after); err != nil {
		return nil, nil, err
	}
	oldRules := eslintSeverities(tableAt(old, "rules"))
	newRules := eslintSeverities(tableAt(now, "rules"))
	weakened = addedAt(old, now, "", [][]string{{"ignorePatterns"}})
	weakened = append(weakened, severityChanges(
		[]string{"off", "warn", "error"}, oldRules, newRules, "rules",
	)...)
	slices.Sort(weakened)
	return weakened, nil, nil
}

func decodeESLint(text string) (map[string]any, error) {
	if doc, err := decodeJSONC(text); err == nil {
		return doc, nil
	}
	return DecodeMap(text)
}

func eslintSeverities(rules map[string]any) map[string]any {
	names := map[string]any{}
	for rule, value := range rules {
		if list, isList := value.([]any); isList && len(list) > 0 {
			value = list[0]
		}
		names[rule] = eslintSeverityName(value)
	}
	return names
}

func eslintSeverityName(value any) string {
	switch fmt.Sprint(value) {
	case "0", "off":
		return "off"
	case "1", "warn":
		return "warn"
	case "2", "error":
		return "error"
	}
	return ""
}

func eslintFlatWeakened(before, after string) (weakened, narrow []string, err error) {
	had := map[string]bool{}
	for line := range strings.SplitSeq(before, "\n") {
		had[strings.TrimSpace(line)] = true
	}
	for line := range strings.SplitSeq(after, "\n") {
		trimmed := strings.TrimSpace(line)
		if !had[trimmed] && isOffLine(trimmed) {
			weakened = append(weakened, "rule line turned off: "+trimmed)
		}
	}
	slices.Sort(weakened)
	return slices.Compact(weakened), nil, nil
}

func isOffLine(line string) bool {
	key, value, found := strings.Cut(line, ":")
	if !found {
		return false
	}
	value = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(value), "["))
	if strings.HasPrefix(value, "'off'") || strings.HasPrefix(value, "\"off\"") {
		return true
	}
	isQuoted := strings.HasPrefix(key, "'") || strings.HasPrefix(key, "\"")
	return isQuoted &&
		(value == "0" || strings.HasPrefix(value, "0,") || strings.HasPrefix(value, "0]"))
}
