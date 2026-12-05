package lintconfig

import (
	"fmt"
	"math"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
)

type bound struct {
	value  float64
	source string
}

type threshold struct {
	name    string
	value   float64
	shown   any
	spec    pass.ParamSpec
	hasSpec bool
}

func (limit threshold) isLowerLoosening() bool {
	return limit.hasSpec && limit.spec.Loosens == pass.LoosensDown
}

func (limit threshold) looseness(value float64) float64 {
	if limit.hasSpec && limit.spec.ZeroDisables && value == 0 {
		return math.Inf(1)
	}
	if limit.isLowerLoosening() {
		return -value
	}
	return value
}

func (limit threshold) loosened(than float64) bool {
	return limit.looseness(limit.value) > limit.looseness(than)
}

func (limit threshold) tighter(candidate, than float64) bool {
	return limit.looseness(candidate) < limit.looseness(than)
}

func (limit threshold) verb() string {
	if limit.isLowerLoosening() {
		return "lowers"
	}
	return "raises"
}

func (limit threshold) side() string {
	if limit.isLowerLoosening() {
		return "below"
	}
	return "above"
}

func (limit threshold) beyond(edge bound) string {
	return fmt.Sprintf(
		"%s %s to %v %s the %s default %v",
		limit.verb(), limit.name, limit.shown, limit.side(), edge.source, edge.value,
	)
}

func presetDefault(preset, analyzerID, param string) (float64, bool) {
	value, found := config.PresetParam(preset, analyzerID, param)
	if !found {
		return 0, false
	}
	return numeric(value)
}

func (limit threshold) reference(presets []string, analyzerID string) (bound, bool) {
	var strictest bound
	for _, preset := range presets {
		candidate, known := presetDefault(preset, analyzerID, limit.name)
		if known && (strictest.source == "" || limit.tighter(candidate, strictest.value)) {
			strictest = bound{value: candidate, source: preset}
		}
	}
	if strictest.source != "" || !limit.hasSpec {
		return strictest, strictest.source != ""
	}
	fallback, err := strconv.ParseFloat(limit.spec.Default, 64)
	return bound{value: fallback, source: "schema"}, err == nil
}

func presetLoosened(before, after string) string {
	if before == "" || config.PresetRank(after) >= config.PresetRank(before) {
		return ""
	}
	if after == "" {
		after = "none"
	}
	return fmt.Sprintf("preset: changes the preset from %s to %s", before, after)
}
