package hook

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

type handbackOutput struct {
	Specific struct {
		Event    string `json:"hookEventName"`
		Context  string `json:"additionalContext"`
		Decision string `json:"permissionDecision"`
		Reason   string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

func handbackPayload(t *testing.T, agentID string) []byte {
	t.Helper()
	return fmt.Appendf(nil,
		`{"session_id":%q,"cwd":"/work/acme/agent","agent_id":%q,"tool_name":"SubagentHandback"}`,
		uniqueSessionID(t), agentID)
}

func TestDispatchSubagentHandback(t *testing.T) {
	t.Parallel()

	errorsOnly := review.Findings{Text: "\nGovernance checks:\n  1 error\n", Errors: 1, Total: 1}
	warningsOnly := review.Findings{Text: "\nGovernance checks:\n  1 warning\n", Total: 1}
	testCases := []struct {
		name         string
		mode         hookcfg.Mode
		found        review.Findings
		agentID      string
		wantDecision string
		wantContext  bool
		wantSilence  bool
	}{
		{
			name: "deny mode denies on errors", mode: hookcfg.ModeDeny, found: errorsOnly,
			agentID: "agent-1", wantDecision: "deny",
		},
		{
			name: "deny mode reports warnings as context", mode: hookcfg.ModeDeny,
			found: warningsOnly, agentID: "agent-1", wantContext: true,
		},
		{
			name: "report mode adds context", found: errorsOnly, agentID: "agent-1",
			wantContext: true,
		},
		{
			name: "a clean tree is silent", mode: hookcfg.ModeDeny, agentID: "agent-1",
			wantSilence: true,
		},
		{
			name: "off is silent", mode: hookcfg.ModeOff, found: errorsOnly, agentID: "agent-1",
			wantSilence: true,
		},
		{
			name: "the main agent is silent", mode: hookcfg.ModeDeny, found: errorsOnly,
			wantSilence: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			entry := hookcfg.Entry{SubagentStop: hookcfg.SubagentStop{Mode: testCase.mode}}
			reviews := review.Set{
				Subagent: func(string, string) review.Findings { return testCase.found },
			}
			disp, out := reviewDispatcher(t, entry, reviews)

			_ = disp.Dispatch("subagent-handback", handbackPayload(t, testCase.agentID))

			raw := strings.TrimSpace(out.String())
			if testCase.wantSilence {
				if raw != "" {
					t.Fatalf("output = %q, want silence", raw)
				}
				return
			}
			var decoded handbackOutput
			if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
				t.Fatalf("unmarshal %q: %v", raw, err)
			}
			got := decoded.Specific
			if got.Event != "PreToolUse" || got.Decision != testCase.wantDecision {
				t.Errorf("output = %q, want a PreToolUse %q decision", raw, testCase.wantDecision)
			}
			if testCase.wantDecision == "deny" && !strings.Contains(got.Reason, "1 error") {
				t.Errorf("reason = %q, want the findings", got.Reason)
			}
			if testCase.wantContext && !strings.Contains(got.Context, "1 ") {
				t.Errorf("context = %q, want the findings", got.Context)
			}
		})
	}
}

func TestDispatchSubagentHandback_RepeatedFindingsPassThrough(t *testing.T) {
	t.Parallel()

	errorsOnly := review.Findings{Text: "\nGovernance checks:\n  1 error\n", Errors: 1, Total: 1}
	entry := hookcfg.Entry{SubagentStop: hookcfg.SubagentStop{Mode: hookcfg.ModeDeny}}
	reviews := review.Set{Subagent: func(string, string) review.Findings { return errorsOnly }}
	disp, out := reviewDispatcher(t, entry, reviews)
	payload := handbackPayload(t, "agent-1")

	_ = disp.Dispatch("subagent-handback", payload)
	first := strings.TrimSpace(out.String())
	out.Reset()
	_ = disp.Dispatch("subagent-handback", payload)

	if first == "" || strings.TrimSpace(out.String()) != "" {
		t.Errorf("first = %q, second = %q, want a deny once and then silence", first, out.String())
	}
}

func TestEvents_SubagentHandbackIsClaudeOnly(t *testing.T) {
	t.Parallel()

	for _, event := range Events() {
		if event.Mode != "subagent-handback" {
			continue
		}
		if event.Host != "PreToolUse" || event.Matcher != "SubagentHandback" ||
			event.CodexMatcher != "" || !event.ClaudeOnly {
			t.Errorf("event = %+v, want a Claude-only PreToolUse row on SubagentHandback", event)
		}
		return
	}
	t.Fatal("no subagent-handback event is wired")
}
