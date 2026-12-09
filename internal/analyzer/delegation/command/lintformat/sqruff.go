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
