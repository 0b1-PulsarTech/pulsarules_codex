package lintformat

import (
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func DecodeTSCText(output []byte) ([]Diagnostic, error) {
	var found []Diagnostic
	for line := range strings.Lines(string(output)) {
		if hit, ok := tscLine(strings.TrimRight(line, "\r\n")); ok {
			found = append(found, hit)
		}
	}
	return found, nil
}

func tscLine(line string) (Diagnostic, bool) {
	const separator = "): "

	file, lineNum, rest := "", 0, line
	if end := strings.Index(line, separator); end > 0 {
		open := strings.LastIndex(line[:end], "(")
		row, _, _ := strings.Cut(line[open+1:end], ",")
		num, err := strconv.Atoi(row)
		if open <= 0 || err != nil {
			return Diagnostic{}, false
		}
		file, lineNum, rest = line[:open], num, line[end+len(separator):]
	}
	level, after, hasLevel := strings.Cut(rest, " ")
	code, message, hasCode := strings.Cut(after, ": ")
	severity, known := tscSeverities()[level]
	if !hasLevel || !hasCode || !known || !strings.HasPrefix(code, "TS") {
		return Diagnostic{}, false
	}
	return Diagnostic{
		Code:     strings.ToLower(code),
		Severity: severity,
		File:     file,
		Line:     lineNum,
		Message:  message,
	}, true
}

func tscSeverities() map[string]finding.Severity {
	return map[string]finding.Severity{
		"error":   finding.SeverityError,
		"warning": finding.SeverityWarning,
		"message": finding.SeverityInfo,
	}
}
