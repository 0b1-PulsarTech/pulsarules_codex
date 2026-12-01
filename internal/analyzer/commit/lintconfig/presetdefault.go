package lintconfig

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
)

func presetDefault(preset, analyzerID, param string) (float64, bool) {
	value, found := config.PresetParam(preset, analyzerID, param)
	if !found {
		return 0, false
	}
	return numeric(value)
}

func strictestDefault(presets []string, analyzerID, param string) (limit float64, source string) {
	for _, preset := range presets {
		candidate, known := presetDefault(preset, analyzerID, param)
		if known && (source == "" || candidate < limit) {
			limit, source = candidate, preset
		}
	}
	return limit, source
}

func raisesPresetDefault(presets []string, now ruleEntry, param string, value float64) string {
	limit, source := strictestDefault(presets, now.id, param)
	if source == "" || value <= limit {
		return ""
	}
	return fmt.Sprintf(
		"raises %s to %v above the %s default %v",
		param,
		now.Params[param],
		source,
		limit,
	)
}

func presetRank(preset string) int {
	switch preset {
	case config.PresetMinimal:
		return 0
	case config.PresetStrict:
		return 2
	}
	return 1
}

func presetLoosened(before, after string) string {
	if before == "" || presetRank(after) >= presetRank(before) {
		return ""
	}
	if after == "" {
		after = "none"
	}
	return fmt.Sprintf("preset: changes the preset from %s to %s", before, after)
}
