package lintformat

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"

type Diagnostic struct {
	Code       string
	Severity   finding.Severity
	File       string
	Line       int
	Message    string
	Suggestion string
	// IsReminder comes from governance itself; no other tool sends it.
	IsReminder bool
}
