package jsrules

import (
	"fmt"
	"path"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/lintconfig/langconfig"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type severity string

const (
	severityOff   severity = "off"
	severityOn    severity = "on"
	severityUnset severity = "unset"
)

func readESLint(files source.Provider, filePath string) Lookup {
	flatNames := []string{
		"eslint.config.js", "eslint.config.mjs", "eslint.config.cjs",
		"eslint.config.ts", "eslint.config.mts", "eslint.config.cts",
	}
	if found, isFound := nearest(files, filePath, flatNames); isFound {
		return flatLookup(found)
	}
	return func(rule string) string { return legacyConfig(files, filePath, rule) }
}

func legacyConfig(files source.Provider, filePath, rule string) string {
	// ESLint reads one of these per directory, the first that exists.
	names := []string{
		".eslintrc.js", ".eslintrc.cjs", ".eslintrc.yaml",
		".eslintrc.yml", ".eslintrc.json", ".eslintrc",
	}
	for _, dir := range ancestors(filePath) {
		found, isFound := readFirst(files, dir, names)
		if !isFound {
			if hasPackageConfig(files, dir) {
				return ""
			}
			continue
		}
		switch legacySeverity(found, rule) {
		case severityOff:
			return found.path
		case severityOn:
			return ""
		case severityUnset:
		}
	}
	return ""
}

func hasPackageConfig(files source.Provider, dir string) bool {
	raw, isRead := files.Read(path.Join(dir, "package.json"))
	if !isRead {
		return false
	}
	doc, err := langconfig.DecodeJSONC(string(raw))
	return err != nil || doc["eslintConfig"] != nil
}

func legacySeverity(found config, rule string) severity {
	// Anything that may turn the rule on answers severityOn, which ends the search unproven.
	base := path.Base(found.path)
	if base != ".eslintrc.json" && base != ".eslintrc" {
		return severityOn
	}
	doc, err := langconfig.DecodeESLint(string(found.raw))
	if err != nil || isRuleOverridden(doc["overrides"], rule) {
		return severityOn
	}
	if level, isSet := table(doc, "rules")[rule]; isSet {
		if isESLintOff(level) {
			return severityOff
		}
		return severityOn
	}
	if doc["extends"] != nil || doc["root"] == true {
		return severityOn
	}
	return severityUnset
}

func isRuleOverridden(overrides any, rule string) bool {
	list, _ := overrides.([]any)
	for _, override := range list {
		entry, _ := override.(map[string]any)
		level, isSet := table(entry, "rules")[rule]
		if entry["extends"] != nil || (isSet && !isESLintOff(level)) {
			return true
		}
	}
	return false
}

func isESLintOff(level any) bool {
	if list, isList := level.([]any); isList && len(list) > 0 {
		level = list[0]
	}
	return langconfig.ESLintSeverityName(fmt.Sprint(level)) == string(severityOff)
}
