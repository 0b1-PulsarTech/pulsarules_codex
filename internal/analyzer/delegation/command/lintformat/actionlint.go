package lintformat

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type actionlintError struct {
	Message  string `json:"message"`
	Filepath string `json:"filepath"`
	Line     int    `json:"line"`
	Kind     string `json:"kind"`
}

func DecodeActionlint(output []byte) ([]Diagnostic, error) {
	var report []actionlintError
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode actionlint json: %w", err)
	}
	found := make([]Diagnostic, 0, len(report))
	for _, item := range report {
		found = append(found, Diagnostic{
			Code:     strings.ReplaceAll(strings.ToLower(item.Kind), "-", "_"),
			Severity: finding.SeverityError,
			File:     item.Filepath,
			Line:     item.Line,
			Message:  item.Message,
		})
	}
	return found, nil
}
