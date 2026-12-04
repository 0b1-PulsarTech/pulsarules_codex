package subagent

import (
	"errors"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestClaudeModel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		tier    knowledge.SubagentTier
		want    string
		wantErr error
	}{
		{"fast", knowledge.TierFast, "haiku", nil},
		{"standard", knowledge.TierStandard, "sonnet", nil},
		{"deep", knowledge.TierDeep, "opus", nil},
		{"unknown", "huge", "", ErrUnknownTier},
		{"empty", "", "", ErrUnknownTier},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := claudeModel(testCase.tier)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf(
					"claudeModel() = %q, %v; want %q, %v",
					got,
					err,
					testCase.want,
					testCase.wantErr,
				)
			}
		})
	}
}

func TestCodexEffort(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		tier    knowledge.SubagentTier
		want    string
		wantErr error
	}{
		{"fast", knowledge.TierFast, "low", nil},
		{"standard", knowledge.TierStandard, "medium", nil},
		{"deep", knowledge.TierDeep, "high", nil},
		{"unknown", "huge", "", ErrUnknownTier},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := codexEffort(testCase.tier)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf(
					"codexEffort() = %q, %v; want %q, %v",
					got,
					err,
					testCase.want,
					testCase.wantErr,
				)
			}
		})
	}
}

func TestClaudeEffort(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		tier    knowledge.SubagentTier
		want    string
		wantErr error
	}{
		{"fast", knowledge.TierFast, "", nil},
		{"standard", knowledge.TierStandard, "medium", nil},
		{"deep", knowledge.TierDeep, "high", nil},
		{"unknown", "huge", "", ErrUnknownTier},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := claudeEffort(testCase.tier)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("claudeEffort() = %q, %v; want %q, %v",
					got, err, testCase.want, testCase.wantErr)
			}
		})
	}
}
