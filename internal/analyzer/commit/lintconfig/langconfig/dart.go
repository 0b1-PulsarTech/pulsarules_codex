package langconfig

import (
	"maps"
	"slices"
)

func dartWeakened(before, after string) (weakened, narrow []string, err error) {
	var old, now map[string]any
	if old, now, err = decodePair(DecodeMap, before, after); err != nil {
		return nil, nil, err
	}
	oldErrors, newErrors := tableAt(old, "analyzer", "errors"), tableAt(now, "analyzer", "errors")
	oldLang, newLang := tableAt(old, "analyzer", "language"), tableAt(now, "analyzer", "language")
	weakened = addedAt(old, now, "", [][]string{{"analyzer", "exclude"}})
	weakened = append(weakened, severityChanges(
		[]string{"ignore", "info", "warning", "error"}, oldErrors, newErrors, "analyzer.errors",
	)...)
	weakened = append(weakened, disabledRules(
		tableAt(old, "linter", "rules"), tableAt(now, "linter", "rules"),
	)...)
	weakened = append(weakened, flagChanges(
		oldLang, newLang, "analyzer.language", turnedOff,
		[]string{"strict-casts", "strict-inference", "strict-raw-types"},
	)...)
	narrow = removedAt(old, now, "", [][]string{{"linter", "rules"}})
	slices.Sort(weakened)
	return weakened, narrow, nil
}

func disabledRules(before, after map[string]any) []string {
	var disabled []string
	for _, rule := range slices.Sorted(maps.Keys(after)) {
		if now, isBool := after[rule].(bool); isBool && !now && before[rule] != false {
			disabled = append(disabled, "linter.rules."+rule+": disabled")
		}
	}
	return disabled
}
