package lintformat

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type shellcheckReport struct {
	Comments []struct {
		File    string `json:"file"`
		Line    int    `json:"line"`
		Level   string `json:"level"`
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"comments"`
}

func DecodeShellcheck(output []byte) ([]Diagnostic, error) {
	var report shellcheckReport
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode shellcheck json1: %w", err)
	}
	found := make([]Diagnostic, 0, len(report.Comments))
	for _, item := range report.Comments {
		found = append(found, Diagnostic{
			Code:     "sc" + strconv.Itoa(item.Code),
			Severity: shellcheckSeverity(item.Level),
			File:     item.File,
			Line:     item.Line,
			Message:  item.Message,
		})
	}
	return found, nil
}

func shellcheckSeverity(level string) finding.Severity {
	switch level {
	case "error":
		return finding.SeverityError
	case "warning":
		return finding.SeverityWarning
	default:
		return finding.SeverityInfo
	}
}
