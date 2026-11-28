package projectfile

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
)

func TestApplyTo_LayoutAndPolicy(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		content     string
		wantLayout  string
		wantPolicy  config.Policy
		wantAllowed []string
		wantMixed   any
	}{
		{name: "no layout and no policy", content: "version: 1\n"},
		{
			name:       "go-service with a generated code policy",
			content:    "version: 1\nlayout: go-service\npolicy: {generated_code: ci, tag_move: unconsumed}\n",
			wantLayout: "go-service",
			wantPolicy: config.Policy{GeneratedCode: "ci", TagMove: "unconsumed"},
			wantAllowed: []string{
				"cmd",
				"internal",
				"pkg",
				"build",
				"tools",
				"docs",
				"database",
				"api",
				"test",
			},
			wantMixed: true,
		},
		{
			name: "an explicit analyzer param beats the layout",
			content: "version: 1\nlayout: go-base\n" +
				"policy: {generated_code: ci}\nanalyzers:\n" +
				"  top-level-dirs: {params: {allowed: [only]}}\n" +
				"  commit-size: {params: {allow_mixed_generated: false}}\n",
			wantLayout:  "go-base",
			wantPolicy:  config.Policy{GeneratedCode: "ci"},
			wantAllowed: []string{"only"},
			wantMixed:   false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file, err := decodeFile([]byte(testCase.content))
			if err != nil {
				t.Fatalf("decodeFile() error = %v", err)
			}
			cfg := config.Defaults()
			if err = file.ApplyTo(cfg); err != nil {
				t.Fatalf("ApplyTo() error = %v", err)
			}
			if cfg.Layout != testCase.wantLayout || cfg.Policy != testCase.wantPolicy {
				t.Errorf("layout, policy = %q, %+v, want %q, %+v",
					cfg.Layout, cfg.Policy, testCase.wantLayout, testCase.wantPolicy)
			}
			params := pass.ParamSet(cfg.Analyzers["top-level-dirs"].Params)
			if got := params.Strings("allowed", nil); !slices.Equal(got, testCase.wantAllowed) {
				t.Errorf("allowed = %v, want %v", got, testCase.wantAllowed)
			}
			const key = "allow_mixed_generated"
			if got := cfg.Analyzers["commit-size"].Params[key]; got != testCase.wantMixed {
				t.Errorf("%s = %v, want %v", key, got, testCase.wantMixed)
			}
		})
	}
}
