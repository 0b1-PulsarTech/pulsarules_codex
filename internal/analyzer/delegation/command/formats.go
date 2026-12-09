package command

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command/lintformat"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command/svelteout"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type diagnostic struct {
	code, file, message, suggestion string
	severity                        finding.Severity
	line                            int
}

type format struct {
	decode         func(output []byte) ([]diagnostic, error)
	reportingExits []int
	precheck       func(root, dir string, listed listing) string
	codegen        func(found []diagnostic, where scope) (kept []diagnostic, notice string)
}

func formats() map[string]format {
	const (
		dartExitInfos = iota + 1
		dartExitWarnings
		dartExitErrors
	)
	const (
		ruffExitViolations = 1
		svelteExitErrors   = 1
		biomeExitErrors    = 1
		sarifExitFindings  = 1
		shellcheckExitHits = 1
		sqruffExitHits     = 1
		actionlintExitHits = 1
		tscExitSkipped     = 1
		tscExitEmitted     = 2
	)
	return map[string]format{
		"actionlint-json": {
			decode:         adapt(lintformat.DecodeActionlint),
			reportingExits: []int{actionlintExitHits},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
		"biome-json": {
			decode:         adapt(lintformat.DecodeBiome),
			reportingExits: []int{biomeExitErrors},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
		"shellcheck-json1": {
			decode:         adapt(lintformat.DecodeShellcheck),
			reportingExits: []int{shellcheckExitHits},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
		"sqruff-json": {
			decode:         adapt(lintformat.DecodeSqruff),
			reportingExits: []int{sqruffExitHits},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
		"dart-analyze-json": {
			decode:         adapt(lintformat.DecodeDartAnalyze),
			reportingExits: []int{dartExitInfos, dartExitWarnings, dartExitErrors},
			precheck:       dartPrecheck,
			codegen:        dartCodegen,
		},
		"ruff-check-json": {
			decode:         adapt(lintformat.DecodeRuff),
			reportingExits: []int{ruffExitViolations},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
		"svelte-check-machine-verbose": {
			decode:         decodeSvelteCheck,
			reportingExits: []int{svelteExitErrors},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
		"sarif-2.1.0": {
			decode:         adapt(lintformat.DecodeSARIF),
			reportingExits: []int{sarifExitFindings},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
		"tsc-text": {
			decode:         adapt(lintformat.DecodeTSCText),
			reportingExits: []int{tscExitSkipped, tscExitEmitted},
			precheck:       noPrecheck,
			codegen:        noCodegen,
		},
	}
}

func decodeSvelteCheck(output []byte) ([]diagnostic, error) {
	severities := map[string]finding.Severity{
		"ERROR": finding.SeverityError, "WARNING": finding.SeverityWarning,
	}
	items := svelteout.Decode(output)
	found := make([]diagnostic, 0, len(items))
	for _, item := range items {
		code := strings.ToLower(item.Code)
		if _, err := strconv.Atoi(code); err == nil {
			code = "ts" + code
		}
		severity, known := severities[item.Level]
		if !known {
			severity = finding.SeverityInfo
		}
		found = append(found, diagnostic{
			code: code, severity: severity, file: item.File, line: item.Line, message: item.Message,
		})
	}
	return found, nil
}

func adapt(
	decode func([]byte) ([]lintformat.Diagnostic, error),
) func([]byte) ([]diagnostic, error) {
	return func(output []byte) ([]diagnostic, error) {
		items, err := decode(output)
		if err != nil {
			return nil, err
		}
		found := make([]diagnostic, 0, len(items))
		for _, item := range items {
			found = append(found, diagnostic{
				code: item.Code, severity: item.Severity, file: item.File, line: item.Line,
				message: item.Message, suggestion: item.Suggestion,
			})
		}
		return found, nil
	}
}

func noPrecheck(string, string, listing) string { return "" }

func noCodegen(found []diagnostic, _ scope) ([]diagnostic, string) { return found, "" }

func Formats() []string {
	return slices.Sorted(maps.Keys(formats()))
}

type Diagnostic struct {
	Code    string
	File    string
	Line    int
	Message string
}

func DecodeOutput(format string, output []byte) ([]Diagnostic, error) {
	known, found := formats()[format]
	if !found {
		return nil, fmt.Errorf("unknown output format %q", format)
	}
	decoded, err := known.decode(output)
	if err != nil {
		return nil, err
	}
	out := make([]Diagnostic, 0, len(decoded))
	for _, item := range decoded {
		out = append(out, Diagnostic{
			Code: item.code, File: item.file, Line: item.line, Message: item.message,
		})
	}
	return out, nil
}

func ReportingExits(format string) []int {
	return formats()[format].reportingExits
}
