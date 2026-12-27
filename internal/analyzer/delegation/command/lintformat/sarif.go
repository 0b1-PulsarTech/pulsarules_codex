package lintformat

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type sarifLog struct {
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool struct {
		Driver struct {
			Name  string      `json:"name"`
			Rules []sarifRule `json:"rules"`
		} `json:"driver"`
	} `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifRule struct {
	ID                   string `json:"id"`
	DefaultConfiguration struct {
		Level string `json:"level"`
	} `json:"defaultConfiguration"`
}

type sarifResult struct {
	RuleID    string `json:"ruleId"`
	RuleIndex *int   `json:"ruleIndex"`
	Rule      struct {
		ID string `json:"id"`
	} `json:"rule"`
	Kind          string `json:"kind"`
	Level         string `json:"level"`
	BaselineState string `json:"baselineState"`
	Suppressions  []struct {
		Status string `json:"status"`
	} `json:"suppressions"`
	Message struct {
		Text string `json:"text"`
		ID   string `json:"id"`
	} `json:"message"`
	Locations []struct {
		PhysicalLocation struct {
			ArtifactLocation struct {
				URI string `json:"uri"`
			} `json:"artifactLocation"`
			Region struct {
				StartLine int `json:"startLine"`
			} `json:"region"`
		} `json:"physicalLocation"`
	} `json:"locations"`
	Fixes []struct {
		Description struct {
			Text string `json:"text"`
		} `json:"description"`
	} `json:"fixes"`
	Properties struct {
		IsReminder bool `json:"reminder"`
	} `json:"properties"`
}

func DecodeSARIF(output []byte) ([]Diagnostic, error) {
	var log sarifLog
	if err := json.Unmarshal(output, &log); err != nil {
		return nil, fmt.Errorf("decode sarif: %w", err)
	}
	if log.Version != "2.1.0" {
		return nil, fmt.Errorf("sarif version %q, want 2.1.0", log.Version)
	}
	tools := map[string]bool{}
	for _, run := range log.Runs {
		tools[strings.ToLower(run.Tool.Driver.Name)] = true
	}
	var found []Diagnostic
	for _, run := range log.Runs {
		prefix := ""
		if len(tools) > 1 {
			prefix = run.Tool.Driver.Name
		}
		for _, result := range run.Results {
			if hit, keep := sarifResultOf(run, result, prefix); keep {
				found = append(found, hit)
			}
		}
	}
	return found, nil
}

func sarifResultOf(run sarifRun, result sarifResult, tool string) (Diagnostic, bool) {
	if sarifSkipped(result) {
		return Diagnostic{}, false
	}
	ruleID, defaultLevel := sarifRuleOf(run, result)
	hit := Diagnostic{
		Code:     sarifCode(tool, ruleID),
		Severity: sarifSeverity(result.Level, defaultLevel),
		Message:  cmpFirst(result.Message.Text, result.Message.ID),

		IsReminder: result.Properties.IsReminder,
	}
	if len(result.Locations) > 0 {
		location := result.Locations[0].PhysicalLocation
		hit.File = sarifPath(location.ArtifactLocation.URI)
		hit.Line = location.Region.StartLine
	}
	if len(result.Fixes) > 0 {
		hit.Suggestion = result.Fixes[0].Description.Text
	}
	return hit, true
}

func sarifSkipped(result sarifResult) bool {
	switch result.Kind {
	case "pass", "notApplicable", "informational":
		return true
	}
	if result.BaselineState == "unchanged" || result.BaselineState == "absent" {
		return true
	}
	for _, suppression := range result.Suppressions {
		if suppression.Status == "" || suppression.Status == "accepted" {
			return true
		}
	}
	return false
}

func sarifRuleOf(run sarifRun, result sarifResult) (id, defaultLevel string) {
	id = cmpFirst(result.RuleID, result.Rule.ID)
	rules := run.Tool.Driver.Rules
	if index := result.RuleIndex; index != nil && *index >= 0 && *index < len(rules) {
		rule := rules[*index]
		return cmpFirst(id, rule.ID), rule.DefaultConfiguration.Level
	}
	for _, rule := range rules {
		if id != "" && rule.ID == id {
			return id, rule.DefaultConfiguration.Level
		}
	}
	return id, ""
}

func cmpFirst(first, second string) string {
	if first != "" {
		return first
	}
	return second
}

func sarifSeverity(level, fallback string) finding.Severity {
	switch cmpFirst(level, fallback) {
	case "error":
		return finding.SeverityError
	case "note", "none":
		return finding.SeverityInfo
	default:
		return finding.SeverityWarning
	}
}

func sarifCode(tool, rule string) string {
	raw := strings.ToLower(strings.Trim(tool+"_"+rule, "_"))
	return strings.Map(func(char rune) rune {
		if char >= 'a' && char <= 'z' || char >= '0' && char <= '9' {
			return char
		}
		return '_'
	}, raw)
}
