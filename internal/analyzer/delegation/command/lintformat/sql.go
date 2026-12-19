package lintformat

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type sqruffViolation struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Range   struct {
		Start struct {
			Line int `json:"line"`
		} `json:"start"`
	} `json:"range"`
}

func DecodeSqruff(output []byte) ([]Diagnostic, error) {
	var report map[string][]sqruffViolation
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode sqruff json: %w", err)
	}
	found := make([]Diagnostic, 0, len(report))
	for _, file := range slices.Sorted(maps.Keys(report)) {
		for _, item := range report[file] {
			found = append(found, Diagnostic{
				Code:     strings.ToLower(item.Code),
				Severity: finding.SeverityWarning,
				File:     file,
				Line:     item.Range.Start.Line,
				Message:  item.Message,
			})
		}
	}
	return found, nil
}

type squawkViolation struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Level    string `json:"level"`
	Message  string `json:"message"`
	Help     string `json:"help"`
	RuleName string `json:"rule_name"`
}

func DecodeSquawk(output []byte) ([]Diagnostic, error) {
	var report []squawkViolation
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode squawk json: %w", err)
	}
	found := make([]Diagnostic, 0, len(report))
	for _, item := range report {
		found = append(found, Diagnostic{
			Code:       strings.ReplaceAll(item.RuleName, "-", "_"),
			Severity:   squawkSeverity(item),
			File:       item.File,
			Line:       item.Line + 1,
			Message:    item.Message,
			Suggestion: item.Help,
		})
	}
	return found, nil
}

func squawkSeverity(item squawkViolation) finding.Severity {
	// Squawk parses Postgres only, so a parse error is a dialect mismatch more than a defect.
	if item.RuleName == "syntax-error" {
		return finding.SeverityWarning
	}
	switch item.Level {
	case "Error":
		return finding.SeverityError
	case "Warning":
		return finding.SeverityWarning
	default:
		return finding.SeverityInfo
	}
}
