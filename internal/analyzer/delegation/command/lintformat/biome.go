package lintformat

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type biomeReport struct {
	Diagnostics []struct {
		Severity string `json:"severity"`
		Message  string `json:"message"`
		Category string `json:"category"`
		Location struct {
			Path  string `json:"path"`
			Start struct {
				Line int `json:"line"`
			} `json:"start"`
		} `json:"location"`
	} `json:"diagnostics"`
}

func DecodeBiome(output []byte) ([]Diagnostic, error) {
	var report biomeReport
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode biome json: %w", err)
	}
	found := make([]Diagnostic, 0, len(report.Diagnostics))
	for _, item := range report.Diagnostics {
		found = append(found, Diagnostic{
			Code:     biomeCode(item.Category),
			Severity: biomeSeverity(item.Severity),
			File:     item.Location.Path,
			Line:     item.Location.Start.Line,
			Message:  item.Message,
		})
	}
	return found, nil
}

func biomeCode(category string) string {
	// "lint/suspicious/noAssignInExpressions" reports as its rule name alone.
	return strings.ToLower(category[strings.LastIndex(category, "/")+1:])
}

func biomeSeverity(level string) finding.Severity {
	switch level {
	case "fatal", "error":
		return finding.SeverityError
	case "warning":
		return finding.SeverityWarning
	default:
		return finding.SeverityInfo
	}
}
