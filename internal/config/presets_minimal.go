package config

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func minimalAnalyzers() map[string]pass.AnalyzerConfig {
	return map[string]pass.AnalyzerConfig{
		// Minimal switches off only the analyzers listed here; the rest stay on.
		"control-flow":       {Enabled: false},
		"shadowing":          {Enabled: false},
		"complexity":         {Enabled: false},
		"magic-number":       {Enabled: false},
		"named-returns":      {Enabled: false},
		"context-discipline": {Enabled: false},
		// Heuristic over call facts in every file; the lightest preset skips it.
		"observer-subscription": {Enabled: false},
		"observer-fanout-send":  {Enabled: false},
		// pprof-labels stays enabled even in minimal: it catches PII leaking
		// into panic tracebacks, so the lightest preset must not disable it.
		"arch-boundary": {Enabled: false},
		"import-cycle":  {Enabled: false},
		golangcilint.ID: {Enabled: false},
		// First-adoption noise: these analyzers flag existing code written before
		// the rules they enforce.
		"test-comment":           {Enabled: false},
		"single-use-declaration": {Enabled: false},
		"doc-comment":            {Enabled: false},
		"body-header-comment":    {Enabled: false},
		"history-narration":      {Enabled: false},
		"variadic-index":         {Enabled: false},
		"flag-parameter":         {Enabled: false},
		"too-many-results":       {Enabled: false},
		"ungrouped-interfaces":   {Enabled: false},
		"package-level-var":      {Enabled: false},
		"package-file-count":     {Enabled: false},
		"markdown-link":          {Enabled: false},
		"port-call-under-lock":   {Enabled: false},
		"port-nil-guard":         {Enabled: false},
		"unclosed-resource":      {Enabled: false},
		"unchecked-value":        {Enabled: false},
		"tracker-reference":      {Enabled: false},
		"mixed-receivers":        {Enabled: false},
		// Minimal keeps upper-case single letters on funcs, methods, types, consts,
		// vars and fields.
		"single-letter-name": {Enabled: true, Params: map[string]any{"exported_only": true}},
	}
}

func minimalSeverities() map[string]string {
	// Adopting the lightest preset must not fail old code that throws.
	return map[string]string{"error-flow/thrown": "reminder"}
}
