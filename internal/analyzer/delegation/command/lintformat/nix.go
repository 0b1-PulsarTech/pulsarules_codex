package lintformat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type deadnixFile struct {
	File    string `json:"file"`
	Results []struct {
		Line    int    `json:"line"`
		Message string `json:"message"`
	} `json:"results"`
}

func DecodeDeadnix(output []byte) ([]Diagnostic, error) {
	return decodeStream(output, "deadnix", func(report deadnixFile) []Diagnostic {
		var found []Diagnostic
		for _, item := range report.Results {
			// A parse error carries no line; statix reports it with a code of its own.
			if item.Line == 0 {
				continue
			}
			found = append(found, Diagnostic{
				Code:     "dead_code",
				Severity: finding.SeverityWarning,
				File:     report.File,
				Line:     item.Line,
				Message:  item.Message,
			})
		}
		return found
	})
}

func decodeStream[Report any](
	output []byte, tool string, each func(Report) []Diagnostic,
) ([]Diagnostic, error) {
	var found []Diagnostic
	stream := json.NewDecoder(bytes.NewReader(output))
	for {
		var report Report
		err := stream.Decode(&report)
		if errors.Is(err, io.EOF) {
			return found, nil
		}
		if err != nil {
			return nil, fmt.Errorf("decode %s json: %w", tool, err)
		}
		found = append(found, each(report)...)
	}
}

type statixFile struct {
	File   string `json:"file"`
	Report []struct {
		Code        int    `json:"code"`
		Severity    string `json:"severity"`
		Diagnostics []struct {
			At struct {
				From struct {
					Line int `json:"line"`
				} `json:"from"`
			} `json:"at"`
			Message    string `json:"message"`
			Suggestion *struct {
				Fix string `json:"fix"`
			} `json:"suggestion"`
		} `json:"diagnostics"`
	} `json:"report"`
}

func DecodeStatix(output []byte) ([]Diagnostic, error) {
	return decodeStream(output, "statix", func(report statixFile) []Diagnostic {
		var found []Diagnostic
		for _, lint := range report.Report {
			for _, item := range lint.Diagnostics {
				hit := Diagnostic{
					Code:     statixCode(lint.Code),
					Severity: statixSeverity(lint.Severity),
					File:     report.File,
					Line:     item.At.From.Line,
					Message:  item.Message,
				}
				if item.Suggestion != nil {
					hit.Suggestion = item.Suggestion.Fix
				}
				found = append(found, hit)
			}
		}
		return found
	})
}

func statixCode(code int) string {
	if code == 0 {
		return "syntax_error"
	}
	return strconv.Itoa(code)
}

func statixSeverity(level string) finding.Severity {
	switch level {
	case "Error":
		return finding.SeverityError
	case "Warn":
		return finding.SeverityWarning
	default:
		return finding.SeverityInfo
	}
}
