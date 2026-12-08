package subagent

import (
	"errors"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRenderWithModels(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		host      Host
		index     int
		models    Models
		wantModel any
	}{
		{"claude default", HostClaude, 1, nil, "sonnet"},
		{
			"claude override", HostClaude, 1,
			Models{HostClaude: {knowledge.TierStandard: "acme-mid"}},
			"acme-mid",
		},
		{
			"claude other tier untouched", HostClaude, 1,
			Models{HostClaude: {knowledge.TierFast: "acme-fast"}},
			"sonnet",
		},
		{
			"claude ignores antigravity map", HostClaude, 1,
			Models{HostAntigravity: {knowledge.TierStandard: "acme-mid"}},
			"sonnet",
		},
		{"antigravity default", HostAntigravity, 2, nil, "flash"},
		{
			"antigravity override", HostAntigravity, 2,
			Models{HostAntigravity: {knowledge.TierFast: "acme-flash"}},
			"acme-flash",
		},
		{
			"antigravity ignores claude map", HostAntigravity, 2,
			Models{HostClaude: {knowledge.TierFast: "acme-fast"}},
			"flash",
		},
		{
			"codex has no model key", HostCodex, 1,
			Models{HostCodex: {knowledge.TierStandard: "acme-mid"}},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := fixtureAgents()[testCase.index].agent
			file, err := RenderWith(testCase.host, agent, "body", testCase.models)
			if err != nil {
				t.Fatalf("RenderWith: %v", err)
			}
			if testCase.host == HostCodex {
				return
			}
			front := frontmatterOf(t, string(file.Body))
			if front["model"] != testCase.wantModel {
				t.Errorf("model = %v, want %v", front["model"], testCase.wantModel)
			}
		})
	}
}

func TestModelsValidate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		models  Models
		wantErr error
	}{
		{"empty", nil, nil},
		{"valid", Models{HostClaude: {knowledge.TierDeep: "acme-big"}}, nil},
		{"unknown host", Models{"vim": {knowledge.TierDeep: "x"}}, ErrUnknownHost},
		{"host without model", Models{HostCodex: {knowledge.TierDeep: "x"}}, ErrUnknownHost},
		{"unknown tier", Models{HostClaude: {"huge": "x"}}, ErrUnknownTier},
		{"blank id", Models{HostClaude: {knowledge.TierFast: "  "}}, ErrEmptyModel},
		{"empty id", Models{HostClaude: {knowledge.TierFast: ""}}, ErrEmptyModel},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			err := testCase.models.Validate()
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestModelsTrimmed(t *testing.T) {
	t.Parallel()

	got := Models{HostClaude: {knowledge.TierFast: "  acme-fast\t"}}.Trimmed()
	if got[HostClaude][knowledge.TierFast] != "acme-fast" {
		t.Fatalf("Trimmed() = %v", got)
	}
}
