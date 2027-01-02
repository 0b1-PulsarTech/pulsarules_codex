package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layout/filesize"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	PresetRecommended = "recommended"
	PresetStrict      = "strict"
	PresetMinimal     = "minimal"
)

type preset struct {
	name       string
	analyzers  func() map[string]pass.AnalyzerConfig
	severities func() map[string]string
}

func presetTable() []preset {
	// Only overrides relative to the default are listed; absent analyzers stay enabled.
	return []preset{
		{name: PresetRecommended},
		{
			name:       PresetStrict,
			analyzers:  strictAnalyzers,
			severities: strictSeverities,
		},
		{
			name:       PresetMinimal,
			analyzers:  minimalAnalyzers,
			severities: minimalSeverities,
		},
	}
}

func strictAnalyzers() map[string]pass.AnalyzerConfig {
	const (
		strictMaxFileLines = 180
		strictMaxFuncLines = 50
		strictMaxParams    = 4
		strictComplexity   = 10
	)
	return map[string]pass.AnalyzerConfig{
		// Same number as the analyzer's default; stated here anyway since this
		// is the policy layer a caller reads to learn the project's limit.
		filesize.ID: {Enabled: true, Params: map[string]any{
			filesize.ParamMaxLines: strictMaxFileLines,
		}},
		"complexity": {Enabled: true, Params: map[string]any{
			"max_complexity": strictComplexity,
			"max_func_lines": strictMaxFuncLines,
			"max_params":     strictMaxParams,
		}},
		"control-flow": {Enabled: true, Params: map[string]any{"forbid_else": true}},
		"forbidden-import": {
			Enabled: true,
			Params:  map[string]any{"imports": []string{"regexp"}},
		},
		"file-role":          {Enabled: true, Params: map[string]any{"roles": strictRoles()}},
		"assertion-position": {Enabled: true, Params: map[string]any{"enabled": true}},
		"forbidden-token": {Enabled: true, Params: map[string]any{
			"tokens": []string{"util", "utils", "helper", "common", "misc", "tt"},
		}},
		"tool-reference": {Enabled: true, Params: map[string]any{
			"terms":  strictToolTerms(),
			"exempt": strictToolExempt(),
		}},
		"field-shape": strictFieldShape(),
		"formatter-drift": {Enabled: true, Params: map[string]any{
			"formatters": []string{"gofumpt", "golines", "ruff", "biome"},
		}},
	}
}

func strictSeverities() map[string]string {
	return map[string]string{"magic-number": "warning"}
}

func strictToolExempt() []string {
	return []string{
		"AGENTS.md", "CLAUDE.md", ".claude/**", ".agents/**", ".cursor/**",
		"opencode.json", ".mcp.json", ".pulsarules*",
	}
}

func strictRoles() []string {
	return []string{"ports", "errors", "models"}
}

func strictToolTerms() []string {
	return []string{
		"claude", "anthropic", "codex", "opencode", "copilot", "chatgpt",
		"co-authored-by", "pulsarules",
	}
}

func (govCfg *GovernanceConfig) ApplyPreset() {
	// Unknown presets are left alone; callers validate the name before this.
	for _, listed := range presetTable() {
		if listed.name == govCfg.Preset {
			govCfg.applyPreset(listed)
		}
	}
}

func (govCfg *GovernanceConfig) applyPreset(listed preset) {
	if listed.analyzers != nil {
		if govCfg.Analyzers == nil {
			govCfg.Analyzers = make(map[string]pass.AnalyzerConfig)
		}
		maps.Copy(govCfg.Analyzers, listed.analyzers())
	}
	if listed.severities == nil {
		return
	}
	for id, level := range listed.severities() {
		govCfg.SetSeverity(id, level)
	}
}

func ValidPreset(name string) bool {
	return slices.Contains(Presets(), name)
}

func Presets() []string {
	table := presetTable()
	names := make([]string, len(table))
	for idx, listed := range table {
		names[idx] = listed.name
	}
	return names
}

func UnknownPreset(subject, name string) string {
	return fmt.Sprintf("%s %q (want %s)", subject, name, strings.Join(Presets(), "|"))
}
