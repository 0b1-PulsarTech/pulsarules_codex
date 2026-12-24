package jsrules

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/lintconfig/langconfig"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func readBiome(files source.Provider, filePath string) Lookup {
	names := []string{"biome.json", "biome.jsonc", ".biome.json", ".biome.jsonc"}
	found, isFound := nearest(files, filePath, names)
	if !isFound {
		return unproven
	}
	doc, err := langconfig.DecodeJSONC(string(found.raw))
	// An extended config's overrides still apply over these rules and may turn one on.
	if err != nil || doc["extends"] != nil {
		return unproven
	}
	return func(rule string) string {
		if isBiomeOff(doc, rule) {
			return found.path
		}
		return ""
	}
}

func isBiomeOff(doc map[string]any, rule string) bool {
	scope, selector, hasGroup := strings.Cut(rule, "/")
	if scope != "lint" || !hasGroup {
		return false
	}
	group, name, _ := strings.Cut(selector, "/")
	value := table(table(doc, "linter"), "rules")[group]
	options, _ := value.(map[string]any)
	isOff := value == "off" || (name != "" && isBiomeLevelOff(options[name]))
	return isOff && !isOverridden(doc["overrides"], group, name)
}

func isBiomeLevelOff(value any) bool {
	if options, hasOptions := value.(map[string]any); hasOptions {
		value = options["level"]
	}
	return value == "off"
}

func isOverridden(overrides any, group, name string) bool {
	list, _ := overrides.([]any)
	// An override may apply to the very file, so one that could turn the rule on voids the proof.
	for _, override := range list {
		entry, _ := override.(map[string]any)
		linter := table(entry, "linter")
		if _, hasDomains := linter["domains"]; hasDomains {
			return true
		}
		rules := table(linter, "rules")
		if hasPreset(rules) {
			return true
		}
		if value, isSet := rules[group]; isSet && !keepsOff(value, name) {
			return true
		}
	}
	return false
}

func hasPreset(rules map[string]any) bool {
	return rules["recommended"] == true || rules["all"] == true
}

func keepsOff(value any, name string) bool {
	options, hasOptions := value.(map[string]any)
	if !hasOptions || hasPreset(options) {
		return value == "off"
	}
	if name != "" {
		level, isSet := options[name]
		return !isSet || isBiomeLevelOff(level)
	}
	for _, level := range options {
		if !isBiomeLevelOff(level) {
			return false
		}
	}
	return true
}

func table(doc map[string]any, key string) map[string]any {
	child, _ := doc[key].(map[string]any)
	return child
}
