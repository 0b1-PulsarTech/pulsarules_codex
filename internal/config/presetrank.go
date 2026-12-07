package config

import "slices"

func presetOrder() []string {
	return []string{PresetMinimal, PresetRecommended, PresetStrict}
}

func PresetRank(name string) int {
	if idx := slices.Index(presetOrder(), name); idx >= 0 {
		return idx
	}
	return slices.Index(presetOrder(), PresetRecommended)
}
