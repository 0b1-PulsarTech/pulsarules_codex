package projectfile

import (
	"maps"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
)

func (val *validator) checkOverrides(entries []OverrideEntry) {
	field := val.root.Key("overrides")
	for idx, override := range entries {
		val.checkOverride(field.Item(idx), override)
	}
}

func (val *validator) checkOverride(field *strictyaml.Field, override OverrideEntry) {
	if len(override.Files) == 0 {
		val.fail(field.Key("files"), "at least one glob is required")
	}
	for _, id := range slices.Sorted(maps.Keys(override.Analyzers)) {
		rules := override.Analyzers[id]
		idField := field.Key("analyzers").Key(id)
		val.checkOverrideAnalyzer(idField, id)
		val.checkSeverity(idField.Key("severity"), rules.Severity)
		val.checkOverrideParams(idField.Key("params"), id, rules.Params)
	}
}
