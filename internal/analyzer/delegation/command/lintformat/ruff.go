package lintformat

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type ruffDiagnostic struct {
	Code     *string `json:"code"`
	Filename string  `json:"filename"`
	Message  string  `json:"message"`
	Location struct {
		Row int `json:"row"`
	} `json:"location"`
	Fix *struct {
		Message string `json:"message"`
	} `json:"fix"`
}

func DecodeRuff(output []byte) ([]Diagnostic, error) {
	var report []ruffDiagnostic
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode ruff json: %w", err)
	}
	found := make([]Diagnostic, 0, len(report))
	for _, item := range report {
		hit := Diagnostic{
			Severity: finding.SeverityWarning,
			File:     item.Filename,
			Line:     item.Location.Row,
			Message:  item.Message,
		}
		hit.Code, hit.Severity = ruffCode(item.Code, hit.Severity)
		if item.Fix != nil {
			hit.Suggestion = item.Fix.Message
		}
		found = append(found, hit)
	}
	return found, nil
}

func ruffCode(code *string, fallback finding.Severity) (string, finding.Severity) {
	// Ruff 0.17 names a syntax error "invalid-syntax"; older releases gave it no code.
	if code == nil {
		return "", finding.SeverityError
	}
	if *code == "invalid-syntax" {
		return *code, finding.SeverityError
	}
	return strings.ToLower(*code), fallback
}
