package lintconfig

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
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

func (judge paramJudge) changedParams(
	was, now ruleEntry, presets []string,
) (wide, tight []string) {
	// A disabled entry is already reported as a disable.
	if now.off() {
		return nil, nil
	}
	specs := judge.thresholds(now.id)
	for _, name := range slices.Sorted(maps.Keys(now.Params)) {
		value, isNumber := numeric(now.Params[name])
		spec, isScheme := specs[name]
		if !isNumber || (isScheme && spec.Loosens == pass.LoosensNever) {
			continue
		}
		limit := threshold{name: name, value: value, shown: now.Params[name], spec: spec}
		limit.hasSpec = isScheme
		reason, isWide := limit.judge(was, now, presets)
		if reason == "" {
			continue
		}
		if isWide {
			wide = append(wide, reason)
			continue
		}
		tight = append(tight, reason)
	}
	return wide, tight
}

func (judge paramJudge) thresholds(analyzerID string) map[string]pass.ParamSpec {
	if judge.schemas == nil {
		return nil
	}
	schema, found := judge.schemas(analyzerID)
	if !found {
		return nil
	}
	specs := make(map[string]pass.ParamSpec)
	for _, spec := range schema.Specs() {
		if spec.Kind == pass.KindInt || spec.Kind == pass.KindCount {
			specs[spec.Name] = spec
		}
	}
	return specs
}

func (limit threshold) judge(was, now ruleEntry, presets []string) (text string, isWide bool) {
	isWide = !now.narrow()
	if earlier, had := numeric(was.Params[limit.name]); had {
		if !limit.loosened(earlier) {
			return "", false
		}
		return limit.change(now), isWide
	}
	bound, found := limit.reference(presets, now.id)
	switch {
	case found && limit.loosened(bound.value) && isWide:
		return limit.beyond(bound), true
	case found && !limit.loosened(bound.value) && !isWide:
		return "", false
	case isWide:
		return fmt.Sprintf("sets %s to %v", limit.name, limit.shown), false
	}
	return limit.change(now), false
}

func (limit threshold) change(now ruleEntry) string {
	text := fmt.Sprintf("%s %s to %v", limit.verb(), limit.name, limit.shown)
	if now.narrow() {
		return text + " for " + now.files[0]
	}
	return text
}
