package lintconfig

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type ruleEntry struct {
	Enabled  *bool          `yaml:"enabled"`
	Severity string         `yaml:"severity"`
	Params   map[string]any `yaml:"params"`
	// files is set by flatten for an override entry; a project-wide entry has none.
	files []string
	id    string
}

type ruleFile struct {
	Preset    string               `yaml:"preset"`
	Analyzers map[string]ruleEntry `yaml:"analyzers"`
	Overrides []struct {
		Files     []string             `yaml:"files"`
		Analyzers map[string]ruleEntry `yaml:"analyzers"`
	} `yaml:"overrides"`
}

func severityRank(name string) (int, bool) {
	rank, ok := map[string]int{"off": -2, "reminder": -1, "info": 0, "warning": 1, "error": 2}[name]
	return rank, ok
}

func (file ruleFile) flatten() map[string]ruleEntry {
	flat := map[string]ruleEntry{}
	for id, entry := range file.Analyzers {
		entry.id = id
		flat["analyzers."+id] = entry
	}
	for _, override := range file.Overrides {
		scope := "overrides[" + strings.Join(override.Files, ",") + "]."
		for id, entry := range override.Analyzers {
			entry.files = override.Files
			entry.id = id
			flat[scope+id] = entry
		}
	}
	return flat
}

type paramJudge struct {
	schemas    SchemaLookup
	severities SeverityLookup
}

func (judge paramJudge) weakened(base, staged string) (weakened, narrow []string, err error) {
	var before, after ruleFile
	if err = yaml.Unmarshal([]byte(base), &before); err != nil {
		return nil, nil, fmt.Errorf("decode base config: %w", err)
	}
	if err = yaml.Unmarshal([]byte(staged), &after); err != nil {
		return nil, nil, fmt.Errorf("decode staged config: %w", err)
	}
	had, now := before.flatten(), after.flatten()
	if reason := presetLoosened(before.Preset, after.Preset); reason != "" {
		weakened = append(weakened, reason)
	}
	presets := []string{before.Preset, after.Preset}
	for key, entry := range now {
		if reason := weakening(
			had[key], entry, judge.defaultSeverity(entry.id),
		); reason != "" {
			weakened = append(weakened, key+": "+reason)
		}
		wide, tight := judge.changedParams(had[key], entry, presets)
		for _, reason := range wide {
			weakened = append(weakened, key+": "+reason)
		}
		for _, reason := range tight {
			narrow = append(narrow, key+": "+reason)
		}
	}
	slices.Sort(weakened)
	slices.Sort(narrow)
	return weakened, narrow, nil
}

func (judge paramJudge) defaultSeverity(analyzerID string) string {
	if judge.severities == nil {
		return ""
	}
	severity, known := judge.severities(analyzerID)
	if !known {
		return ""
	}
	return severity.String()
}

func weakening(was, now ruleEntry, defaultSeverity string) string {
	isOffNow := now.Enabled != nil && !*now.Enabled
	wasOff := was.Enabled != nil && !*was.Enabled
	if isOffNow && !wasOff {
		return "disables the analyzer"
	}
	if was.Severity == "" {
		was.Severity = defaultSeverity
	}
	return severityWeakening(was.Severity, now.Severity)
}

func severityWeakening(was, now string) string {
	rank, known := severityRank(now)
	if !known || now == was {
		return ""
	}
	if now == "off" {
		return "sets severity off"
	}
	oldRank, hadOld := severityRank(was)
	switch {
	case hadOld && rank < oldRank:
		return fmt.Sprintf("downgrades severity from %s to %s", was, now)
	case !hadOld && now != "error":
		return "overrides severity to " + now
	}
	return ""
}
