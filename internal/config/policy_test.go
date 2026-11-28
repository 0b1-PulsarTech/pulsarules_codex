package config

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestPolicyValues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		key  string
		want []string
	}{
		{"commit gate", PolicyCommitGate, []string{"every-commit", "final-tree"}},
		{"generated code", PolicyGeneratedCode, []string{"own-commit", "ci"}},
		{"tag move", PolicyTagMove, []string{"never", "unconsumed"}},
		{"unknown key", "foo", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := PolicyValues(testCase.key); !slices.Equal(got, testCase.want) {
				t.Fatalf("PolicyValues(%q) = %v, want %v", testCase.key, got, testCase.want)
			}
		})
	}
}

func TestUnknownPolicy(t *testing.T) {
	t.Parallel()

	got := UnknownPolicy(PolicyTagMove, "always")
	if want := `unknown tag_move "always" (want never|unconsumed)`; got != want {
		t.Fatalf("UnknownPolicy() = %q, want %q", got, want)
	}
}

func TestApplyPolicy(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		policy     Policy
		wantParams map[string]any
		wantInGit  bool
	}{
		{name: "unset policy sets nothing"},
		{
			name:   "commit gate and tag move set nothing",
			policy: Policy{CommitGate: "final-tree", TagMove: "unconsumed"},
		},
		{
			name:       "own-commit forbids mixing, so allow_mixed_generated is false",
			policy:     Policy{GeneratedCode: "own-commit"},
			wantParams: map[string]any{"allow_mixed_generated": false},
			wantInGit:  true,
		},
		{
			name:       "ci leaves generated files to generated-in-git, so commit-size ignores mixing",
			policy:     Policy{GeneratedCode: "ci"},
			wantParams: map[string]any{"allow_mixed_generated": true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cfg := Defaults()
			cfg.Policy = testCase.policy
			cfg.ApplyPolicy()

			got, listed := cfg.Analyzers["commit-size"]
			if len(testCase.wantParams) == 0 {
				if listed {
					t.Fatalf("commit-size entry = %+v, want none", got)
				}
				if _, isGenListed := cfg.Analyzers["generated-in-git"]; isGenListed {
					t.Fatalf("generated-in-git is listed, want no entry")
				}
				return
			}
			if value := cfg.Analyzers["generated-in-git"].Params["generated_in_git"]; value != testCase.wantInGit {
				t.Errorf("generated-in-git param = %v, want %v", value, testCase.wantInGit)
			}
			if value, isSet := got.Params["generated_in_git"]; isSet {
				t.Errorf("commit-size generated_in_git = %v, want it unset", value)
			}
			for key, want := range testCase.wantParams {
				if value := got.Params[key]; value != want {
					t.Errorf("param %q = %v, want %v", key, value, want)
				}
			}
			if !got.Enabled {
				t.Errorf("commit-size entry is disabled, want enabled")
			}
		})
	}
}

func TestApplyPolicy_UnregisteredAnalyzer(t *testing.T) {
	t.Parallel()

	cfg := Defaults()
	cfg.Policy = Policy{GeneratedCode: "ci"}
	cfg.ApplyPolicy()

	analysis := cfg.Analysis()
	if !analysis.Enabled("commit-size") {
		t.Fatalf("commit-size is off after ApplyPolicy, want the analyzer left running")
	}
	params := pass.ParamSet(analysis.Analyzers["commit-size"].Params)
	if got := params.Bool("allow_mixed_generated", false); !got {
		t.Fatalf("allow_mixed_generated = %v, want true", got)
	}
}
