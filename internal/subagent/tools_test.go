package subagent

import (
	"errors"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestDenied(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		access       knowledge.SubagentAccess
		deny         []string
		wantClaude   []string
		wantOpencode []string
	}{
		{
			"read-only", knowledge.AccessReadOnly, nil,
			[]string{"Agent", "Write", "Edit", "NotebookEdit"},
			[]string{"subagent", "edit"},
		},
		{"writer", knowledge.AccessWriter, nil, []string{"Agent"}, []string{"subagent"}},
		{"tests-only", knowledge.AccessTestsOnly, nil, []string{"Agent"}, []string{"subagent"}},
		{
			"plan-file keeps Write on Claude", knowledge.AccessPlanFile, nil,
			[]string{"Agent", "Edit", "NotebookEdit"},
			[]string{"subagent", "edit"},
		},
		{
			"shell and web", knowledge.AccessWriter,
			[]string{"shell", "web"},
			[]string{"Agent", "Bash", "WebFetch", "WebSearch"},
			[]string{"subagent", "shell", "webfetch", "websearch"},
		},
		{
			"duplicates collapse", knowledge.AccessReadOnly,
			[]string{"web", "web"},
			[]string{"Agent", "Write", "Edit", "NotebookEdit", "WebFetch", "WebSearch"},
			[]string{"subagent", "edit", "webfetch", "websearch"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := knowledge.Subagent{
				ID: "x", Access: testCase.access, DenyTools: testCase.deny,
			}
			gotClaude, err := claudeDenied(agent)
			if err != nil || !slices.Equal(gotClaude, testCase.wantClaude) {
				t.Errorf("claudeDenied() = %v, %v; want %v", gotClaude, err, testCase.wantClaude)
			}
			gotOpencode, err := opencodeDenied(agent)
			if err != nil || !slices.Equal(gotOpencode, testCase.wantOpencode) {
				t.Errorf(
					"opencodeDenied() = %v, %v; want %v",
					gotOpencode,
					err,
					testCase.wantOpencode,
				)
			}
		})
	}
}

func TestDenied_UnknownTool(t *testing.T) {
	t.Parallel()

	agent := knowledge.Subagent{ID: "x", Access: knowledge.AccessWriter, DenyTools: []string{"gpu"}}
	if _, err := claudeDenied(agent); !errors.Is(err, ErrUnknownTool) {
		t.Errorf("claudeDenied err = %v, want ErrUnknownTool", err)
	}
	if _, err := opencodeDenied(agent); !errors.Is(err, ErrUnknownTool) {
		t.Errorf("opencodeDenied err = %v, want ErrUnknownTool", err)
	}
}

func TestAccessContract(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		access       knowledge.SubagentAccess
		wantErr      error
		wantResidual bool
	}{
		{"read-only", knowledge.AccessReadOnly, nil, true},
		{"writer", knowledge.AccessWriter, nil, false},
		{"tests-only", knowledge.AccessTestsOnly, nil, true},
		{"plan-file", knowledge.AccessPlanFile, nil, true},
		{"unknown", "root", ErrUnknownAccess, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			text, err := accessContract(testCase.access)
			if !errors.Is(err, testCase.wantErr) || (err == nil && text == "") {
				t.Fatalf("accessContract() = %q, %v", text, err)
			}
			if got := residualContract(testCase.access) != ""; got != testCase.wantResidual {
				t.Errorf("residual = %v, want %v", got, testCase.wantResidual)
			}
		})
	}
}

func TestClaudeDenied_UnusedMCP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		unused []string
		want   []string
	}{
		{"none configured", nil, []string{"Agent", "Write", "Edit", "NotebookEdit"}},
		{
			"unused servers",
			[]string{"lific", "dart"},
			[]string{"Agent", "Write", "Edit", "NotebookEdit", "mcp__lific", "mcp__dart"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := knowledge.Subagent{
				ID: "scribe", Access: knowledge.AccessReadOnly, UnusedMCP: testCase.unused,
			}
			got, err := claudeDenied(agent)
			if err != nil {
				t.Fatalf("claudeDenied: %v", err)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("denied = %v, want %v", got, testCase.want)
			}
		})
	}
}
