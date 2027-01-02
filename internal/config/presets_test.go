package config

import (
	"reflect"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestApplyPreset_RecommendedDefaults(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Preset = PresetRecommended
	cfg.ApplyPreset()

	if isEnabled(cfg, "complexity") != true {
		t.Error("complexity should be enabled in recommended")
	}
}

func TestApplyPreset_Minimal(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Preset = PresetMinimal
	cfg.ApplyPreset()

	if isEnabled(cfg, "complexity") {
		t.Error("complexity should be disabled in minimal preset")
	}
	if isEnabled(cfg, "magic-number") {
		t.Error("magic-number should be disabled in minimal preset")
	}
	if isEnabled(cfg, "arch-boundary") {
		t.Error("arch-boundary should be disabled in minimal preset")
	}
	if !isEnabled(cfg, "file-size") {
		t.Error("file-size should be enabled in minimal preset")
	}
	if !isEnabled(cfg, "naming") {
		t.Error("naming should be enabled in minimal preset")
	}
	if isEnabled(cfg, "context-discipline") {
		t.Error("context-discipline should be disabled in minimal preset")
	}
	if isEnabled(cfg, "observer-subscription") {
		t.Error("observer-subscription should be disabled in minimal preset")
	}
	if !isEnabled(cfg, "pprof-labels") {
		t.Error("pprof-labels should stay enabled in minimal preset: it is a security check")
	}
	if isEnabled(cfg, "test-comment") {
		t.Error("test-comment should be disabled in minimal preset")
	}
	if isEnabled(cfg, "single-use-declaration") {
		t.Error("single-use-declaration should be disabled in minimal preset")
	}
	if got := effectiveSeverity(
		cfg,
		"error-flow/thrown",
		finding.SeverityWarning,
	); got != "reminder" {
		t.Errorf("error-flow/thrown severity = %s, want reminder", got)
	}
	if isEnabled(cfg, "mixed-receivers") {
		t.Error("mixed-receivers should be disabled in minimal preset")
	}
}

func TestApplyPreset_Strict(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Preset = PresetStrict
	cfg.ApplyPreset()

	if !isEnabled(cfg, "file-size") {
		t.Error("file-size should be enabled in strict preset")
	}
	if !isEnabled(cfg, "complexity") {
		t.Error("complexity should be enabled in strict preset")
	}
	formatters, ok := cfg.Analyzers["formatter-drift"].Params["formatters"].([]string)
	if !ok || !slices.Contains(formatters, "ruff") || !slices.Contains(formatters, "gofumpt") ||
		!slices.Contains(formatters, "biome") {
		t.Errorf("strict preset formatters = %v, want gofumpt, ruff and biome", formatters)
	}
}

func TestApplyPreset_UnknownIsNoOp(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Preset = "unknown"
	cfg.ApplyPreset()

	if !isEnabled(cfg, "complexity") {
		t.Error("complexity should still be enabled after unknown preset")
	}
}

func TestApplyPreset_StrictOverridesMaxLinesParam(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Preset = PresetStrict
	cfg.ApplyPreset()

	maxLines := cfg.Analyzers["file-size"].Params["max_lines"]
	if maxLines != 180 {
		t.Errorf("expected max_lines=180 in strict preset, got %v", maxLines)
	}
	if got := cfg.Analyzers["complexity"].Params["max_complexity"]; got != 10 {
		t.Errorf("strict max_complexity = %v, want 10", got)
	}
}

func TestValidPreset(t *testing.T) {
	t.Parallel()

	if !ValidPreset(PresetRecommended) {
		t.Error("recommended should be valid")
	}
	if !ValidPreset(PresetStrict) {
		t.Error("strict should be valid")
	}
	if !ValidPreset(PresetMinimal) {
		t.Error("minimal should be valid")
	}
	if ValidPreset("unknown") {
		t.Error("unknown should not be valid")
	}
}

func TestPresets(t *testing.T) {
	t.Parallel()

	const wantPresetCount = 3

	list := Presets()
	if len(list) != wantPresetCount {
		t.Fatalf("expected %d presets, got %d: %v", wantPresetCount, len(list), list)
	}
	if list[0] != PresetRecommended {
		t.Errorf("first preset should be recommended, got %q", list[0])
	}
}

func TestApplyPreset_MinimalDisablesNewAnalyzers(t *testing.T) {
	t.Parallel()

	testCases := []string{
		"doc-comment",
		"body-header-comment",
		"history-narration",
		"variadic-index",
		"flag-parameter",
		"too-many-results",
		"ungrouped-interfaces",
		"package-level-var",
		"package-file-count",
		"unclosed-resource",
		"unchecked-value",
	}

	for _, testCase := range testCases {
		t.Run(testCase, func(t *testing.T) {
			t.Parallel()

			cfg := Defaults()
			cfg.Preset = PresetMinimal
			cfg.ApplyPreset()

			if isEnabled(cfg, testCase) {
				t.Errorf("%s should be disabled in minimal preset", testCase)
			}
		})
	}
}

func TestApplyPreset_MinimalSingleLetters(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Preset = PresetMinimal
	cfg.ApplyPreset()

	got := cfg.Analyzers["single-letter-name"]
	if !got.Enabled || got.Params["exported_only"] != true {
		t.Fatalf("single-letter-name = %+v, want enabled with exported_only", got)
	}
}

func TestPresetTable(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		preset     string
		wantValid  bool
		wantNilMap bool
	}{
		{
			name: "recommended lists no override", preset: PresetRecommended,
			wantValid: true, wantNilMap: true,
		},
		{name: "strict lists overrides", preset: PresetStrict, wantValid: true},
		{name: "minimal lists overrides", preset: PresetMinimal, wantValid: true},
		{name: "empty is not a preset", preset: ""},
		{name: "case matters", preset: "Strict"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := ValidPreset(testCase.preset); got != testCase.wantValid {
				t.Errorf("ValidPreset(%q) = %v, want %v", testCase.preset, got, testCase.wantValid)
			}
			cfg := &GovernanceConfig{Preset: testCase.preset}
			cfg.ApplyPreset()
			if (cfg.Analyzers == nil) != (testCase.wantNilMap || !testCase.wantValid) {
				t.Errorf("Analyzers = %v after ApplyPreset(%q)", cfg.Analyzers, testCase.preset)
			}
		})
	}
}

//nolint:paralleltest // testing.AllocsPerRun panics inside a parallel test.
func TestPresets_ReadNamesWithoutBuildingOverrides(t *testing.T) {
	const namesOnly = 1
	testCases := []struct {
		name string
		call func()
	}{
		{"Presets", func() { _ = Presets() }},
		{"ValidPreset", func() { _ = ValidPreset(PresetStrict) }},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if allocs := testing.AllocsPerRun(10, testCase.call); allocs > namesOnly {
				t.Fatalf("%s allocates %v times, want at most %d (the name slice)",
					testCase.name, allocs, namesOnly)
			}
		})
	}
}

func TestUnknownPreset(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		subject string
		preset  string
		want    string
	}{
		{
			"flag wording", "invalid --preset", "stict",
			`invalid --preset "stict" (want recommended|strict|minimal)`,
		},
		{
			"file wording", "unknown preset", "wild",
			`unknown preset "wild" (want recommended|strict|minimal)`,
		},
		{
			"empty name is quoted", "unknown preset", "",
			`unknown preset "" (want recommended|strict|minimal)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := UnknownPreset(testCase.subject, testCase.preset); got != testCase.want {
				t.Fatalf("UnknownPreset() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func strictAdditions() map[string]map[string]any {
	return map[string]map[string]any{
		"control-flow":       {"forbid_else": true},
		"forbidden-import":   {"imports": []string{"regexp"}},
		"file-role":          {"roles": []string{"ports", "errors", "models"}},
		"assertion-position": {"enabled": true},
		"forbidden-token": {
			"tokens": []string{"util", "utils", "helper", "common", "misc", "tt"},
		},
		"tool-reference": {"terms": []string{
			"claude", "anthropic", "codex", "opencode", "copilot", "chatgpt",
			"co-authored-by", "pulsarules",
		}, "exempt": []string{
			"AGENTS.md", "CLAUDE.md", ".claude/**", ".agents/**", ".cursor/**",
			"opencode.json", ".mcp.json", ".pulsarules*",
		}},
	}
}

func TestApplyPreset_StrictAdditions(t *testing.T) {
	t.Parallel()

	for id, wantParams := range strictAdditions() {
		t.Run(id, func(t *testing.T) {
			t.Parallel()

			cfg := Defaults()
			cfg.Preset = PresetStrict
			cfg.ApplyPreset()

			got := cfg.Analyzers[id]
			if !got.Enabled {
				t.Fatalf("%s should be enabled in strict", id)
			}
			for key, want := range wantParams {
				if !reflect.DeepEqual(got.Params[key], want) {
					t.Errorf("%s.%s = %v, want %v", id, key, got.Params[key], want)
				}
			}
		})
	}
}

func TestApplyPreset_StrictMagicNumberWarning(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		preset string
		want   int
	}{
		{"strict raises to warning", PresetStrict, 1},
		{"recommended keeps the default", PresetRecommended, 0},
		{"minimal lowers the thrown warning", PresetMinimal, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg := Defaults()
			cfg.Preset = testCase.preset
			cfg.ApplyPreset()

			if len(cfg.SeverityRules) != testCase.want {
				t.Fatalf("got %d severity rules, want %d", len(cfg.SeverityRules), testCase.want)
			}
			if testCase.preset != PresetStrict {
				return
			}
			rule := cfg.SeverityRules[0].Analyzers["magic-number"]
			if rule.Severity != "warning" {
				t.Errorf("magic-number severity = %q, want warning", rule.Severity)
			}
		})
	}
}

func TestApplyPreset_RecommendedAddsNothing(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Preset = PresetRecommended
	cfg.ApplyPreset()

	if len(cfg.Analyzers) != 0 || len(cfg.SeverityRules) != 0 {
		t.Fatalf("recommended changed the config: %v %v", cfg.Analyzers, cfg.SeverityRules)
	}
}

func TestGovernanceConfig_applyPreset(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		listed       preset
		wantAnalyzer bool
		wantSeverity int
	}{
		{"nothing listed", preset{name: "x"}, false, 0},
		{
			"severities only",
			preset{name: "x", severities: func() map[string]string {
				return map[string]string{"magic-number": "warning"}
			}},
			false, 1,
		},
		{
			"analyzers only",
			preset{name: "x", analyzers: func() map[string]pass.AnalyzerConfig {
				return map[string]pass.AnalyzerConfig{"naming": {Enabled: true}}
			}},
			true, 0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg := Defaults()
			cfg.applyPreset(testCase.listed)

			if _, got := cfg.Analyzers["naming"]; got != testCase.wantAnalyzer {
				t.Errorf("naming listed = %v, want %v", got, testCase.wantAnalyzer)
			}
			if len(cfg.SeverityRules) != testCase.wantSeverity {
				t.Errorf(
					"severity rules = %d, want %d",
					len(cfg.SeverityRules),
					testCase.wantSeverity,
				)
			}
		})
	}
}

func TestPresetParam(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		preset   string
		analyzer string
		param    string
		want     any
		wantOK   bool
	}{
		{"strict value", PresetStrict, "complexity", "max_params", 4, true},
		{"unknown param", PresetStrict, "complexity", "nope", nil, false},
		{"unknown analyzer", PresetStrict, "nope", "max_params", nil, false},
		{"preset without analyzers", PresetRecommended, "complexity", "max_params", nil, false},
		{"unknown preset", "acme", "complexity", "max_params", nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, ok := PresetParam(
				testCase.preset, testCase.analyzer, testCase.param,
			)
			if ok != testCase.wantOK || got != testCase.want {
				t.Fatalf("got (%v, %v), want (%v, %v)", got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}

func TestApplyPreset_LooseDictInEveryPreset(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]bool{
		PresetMinimal: true, PresetRecommended: true, PresetStrict: true,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg := Defaults()
			cfg.Preset = name
			cfg.ApplyPreset()
			if got := isEnabled(cfg, "loose-dict"); got != want {
				t.Fatalf("loose-dict enabled = %v, want %v", got, want)
			}
		})
	}
}
