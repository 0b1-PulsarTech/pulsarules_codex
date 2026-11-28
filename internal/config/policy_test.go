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
	}{
		{name: "unset policy sets nothing"},
		{
			name:   "commit gate and tag move set nothing",
			policy: Policy{CommitGate: "final-tree", TagMove: "unconsumed"},
		},
		{
			name:       "own-commit forbids mixing, so allow_mixed_generated is false",
			policy:     Policy{GeneratedCode: "own-commit"},
			wantParams: map[string]any{"allow_mixed_generated": false, "generated_in_git": true},
		},
		{
			name:       "ci flags generated files in a commit and never allows mixing",
			policy:     Policy{GeneratedCode: "ci"},
			wantParams: map[string]any{"allow_mixed_generated": false, "generated_in_git": false},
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
				return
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
	if got := params.Bool("generated_in_git", true); got {
		t.Fatalf("generated_in_git = %v, want false", got)
	}
}
