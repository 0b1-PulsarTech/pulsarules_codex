package command

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type dartReport struct {
	Version     int              `json:"version"`
	Diagnostics []dartDiagnostic `json:"diagnostics"`
}

type dartDiagnostic struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Location struct {
		File  string `json:"file"`
		Range struct {
			Start struct {
				Line int `json:"line"`
			} `json:"start"`
		} `json:"range"`
	} `json:"location"`
	ProblemMessage    string `json:"problemMessage"`
	CorrectionMessage string `json:"correctionMessage"`
}

func decodeDartAnalyze(output []byte) ([]diagnostic, error) {
	const dartReportVersion = 1

	var report dartReport
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode dart analyze json: %w", err)
	}
	if report.Version != dartReportVersion {
		return nil, fmt.Errorf(
			"dart analyze json version %d, want %d", report.Version, dartReportVersion,
		)
	}
	found := make([]diagnostic, 0, len(report.Diagnostics))
	for _, item := range report.Diagnostics {
		found = append(found, diagnostic{
			code:       item.Code,
			severity:   dartSeverity(item.Severity),
			file:       item.Location.File,
			line:       item.Location.Range.Start.Line,
			message:    item.ProblemMessage,
			suggestion: item.CorrectionMessage,
		})
	}
	return found, nil
}

func dartSeverity(name string) finding.Severity {
	switch name {
	case "ERROR":
		return finding.SeverityError
	case "INFO":
		return finding.SeverityInfo
	default:
		// An unknown level is surfaced, not hidden: warning is the middle rung.
		return finding.SeverityWarning
	}
}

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

func decodeRuffJSON(output []byte) ([]diagnostic, error) {
	var report []ruffDiagnostic
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("decode ruff json: %w", err)
	}
	found := make([]diagnostic, 0, len(report))
	for _, item := range report {
		hit := diagnostic{
			severity: finding.SeverityWarning,
			file:     item.Filename,
			line:     item.Location.Row,
			message:  item.Message,
		}
		hit.code, hit.severity = ruffCode(item.Code, hit.severity)
		if item.Fix != nil {
			hit.suggestion = item.Fix.Message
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

func decodeTSCText(output []byte) ([]diagnostic, error) {
	var found []diagnostic
	for line := range strings.Lines(string(output)) {
		if hit, ok := tscLine(strings.TrimRight(line, "\r\n")); ok {
			found = append(found, hit)
		}
	}
	return found, nil
}

func tscLine(line string) (diagnostic, bool) {
	const separator = "): "

	file, lineNum, rest := "", 0, line
	if end := strings.Index(line, separator); end > 0 {
		open := strings.LastIndex(line[:end], "(")
		row, _, _ := strings.Cut(line[open+1:end], ",")
		num, err := strconv.Atoi(row)
		if open <= 0 || err != nil {
			return diagnostic{}, false
		}
		file, lineNum, rest = line[:open], num, line[end+len(separator):]
	}
	level, after, hasLevel := strings.Cut(rest, " ")
	code, message, hasCode := strings.Cut(after, ": ")
	severity, known := tscSeverities()[level]
	if !hasLevel || !hasCode || !known || !strings.HasPrefix(code, "TS") {
		return diagnostic{}, false
	}
	return diagnostic{
		code:     strings.ToLower(code),
		severity: severity,
		file:     file,
		line:     lineNum,
		message:  message,
	}, true
}

func tscSeverities() map[string]finding.Severity {
	return map[string]finding.Severity{
		"error":   finding.SeverityError,
		"warning": finding.SeverityWarning,
		"message": finding.SeverityInfo,
	}
}
