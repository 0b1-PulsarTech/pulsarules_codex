package config

import (
	"maps"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestLayouts(t *testing.T) {
	t.Parallel()

	if got, want := Layouts(), []string{"go-base", "go-service"}; !slices.Equal(got, want) {
		t.Fatalf("Layouts() = %v, want %v", got, want)
	}
}

func TestValidLayout(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  bool
	}{
		{"go-base", "go-base", true},
		{"go-service", "go-service", true},
		{"unknown", "foo", false},
		{"empty", "", false},
		{"case differs", "Go-Base", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := ValidLayout(testCase.input); got != testCase.want {
				t.Fatalf("ValidLayout(%q) = %v, want %v", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestUnknownLayout(t *testing.T) {
	t.Parallel()

	got := UnknownLayout("unknown layout", "foo")
	if want := `unknown layout "foo" (want go-base|go-service)`; got != want {
		t.Fatalf("UnknownLayout() = %q, want %q", got, want)
	}
}

func TestApplyLayout(t *testing.T) {
	t.Parallel()

	base := []string{"cmd", "internal", "pkg", "build", "tools", "docs"}
	testCases := []struct {
		name        string
		layout      string
		seeded      map[string]pass.AnalyzerConfig
		wantAllowed []string
		wantExempt  []string
	}{
		{name: "unset layout changes nothing"},
		{name: "unknown layout changes nothing", layout: "foo"},
		{
			name:        "go-base allows the base set",
			layout:      LayoutGoBase,
			wantAllowed: base,
			wantExempt: []string{
				"internal/*/dbgen/**", "internal/*/*/dbgen/**", "internal/dbgen/**",
			},
		},
		{
			name:        "go-service adds database, api and test",
			layout:      LayoutGoService,
			wantAllowed: append(slices.Clone(base), "database", "api", "test"),
			wantExempt: []string{
				"internal/*/dbgen/**", "internal/*/*/dbgen/**", "internal/dbgen/**",
			},
		},
		{
			name:   "an existing exempt list is kept without duplicates",
			layout: LayoutGoBase,
			seeded: map[string]pass.AnalyzerConfig{
				"package-file-count": {Enabled: true, Params: map[string]any{
					"exempt": []string{"gen/**", "internal/dbgen/**"},
				}},
			},
			wantAllowed: base,
			wantExempt: []string{
				"gen/**", "internal/dbgen/**", "internal/*/dbgen/**", "internal/*/*/dbgen/**",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg := Defaults()
			maps.Copy(cfg.Analyzers, testCase.seeded)
			cfg.Layout = testCase.layout
			cfg.ApplyLayout()

			params := pass.ParamSet(cfg.Analyzers["top-level-dirs"].Params)
			if got := params.Strings("allowed", nil); !slices.Equal(got, testCase.wantAllowed) {
				t.Errorf("allowed = %v, want %v", got, testCase.wantAllowed)
			}
			exempt := pass.ParamSet(cfg.Analyzers["package-file-count"].Params)
			got := exempt.Strings("exempt", nil)
			slices.Sort(got)
			slices.Sort(testCase.wantExempt)
			if !slices.Equal(got, testCase.wantExempt) {
				t.Errorf("exempt = %v, want %v", got, testCase.wantExempt)
			}
		})
	}
}
