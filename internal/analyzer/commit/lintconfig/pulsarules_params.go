package lintconfig

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func numeric(value any) (float64, bool) {
	switch val := value.(type) {
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case float64:
		return val, true
	}
	return 0, false
}

func (entry ruleEntry) off() bool {
	return entry.Enabled != nil && !*entry.Enabled
}

func (entry ruleEntry) narrow() bool {
	return len(entry.files) == 1 && !strings.ContainsAny(entry.files[0], `*?[{\`)
}

func raisedParams(was, now ruleEntry, presets []string) (wide, tight []string) {
	// A disabled entry is already reported as a disable.
	if now.off() {
		return nil, nil
	}
	for _, name := range slices.Sorted(maps.Keys(now.Params)) {
		value, isNumber := numeric(now.Params[name])
		if !isNumber {
			continue
		}
		earlier, had := numeric(was.Params[name])
		if had && value <= earlier {
			continue
		}
		if !had && !now.narrow() {
			reason := raisesPresetDefault(presets, now, name, value)
			if reason != "" {
				wide = append(wide, reason)
				continue
			}
			tight = append(tight, fmt.Sprintf("sets %s to %v", name, now.Params[name]))
			continue
		}
		reason := fmt.Sprintf("raises %s to %v", name, now.Params[name])
		if !now.narrow() {
			wide = append(wide, reason)
			continue
		}
		tight = append(tight, reason+" for "+now.files[0])
	}
	return wide, tight
}
