package hook

import (
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/marker"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

func TestBumpToolCalls_SharesTheRemindCounter(t *testing.T) {
	testCases := []struct {
		name    string
		payload string
		agentID string
	}{
		{"main agent", `{"session_id":"fast-main","tool_name":"Read"}`, ""},
		{"subagent", `{"session_id":"fast-sub","agent_id":"sub-1","tool_name":"Read"}`, "sub-1"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			session := newSessionTracker(decodeHookPayload([]byte(testCase.payload)).SessionID)
			agent := trigger.AgentKey(testCase.agentID)
			const key, calls = "k", 2

			first := session.BlockOrRemind(agent, key, time.Hour, calls)
			BumpToolCalls([]byte(testCase.payload))
			second := session.BlockOrRemind(agent, key, time.Hour, calls)
			BumpToolCalls([]byte(testCase.payload))
			third := session.BlockOrRemind(agent, key, time.Hour, calls)

			got := []marker.Verdict{first, second, third}
			want := []marker.Verdict{marker.VerdictBlock, marker.VerdictQuiet, marker.VerdictRemind}
			for idx := range want {
				if got[idx] != want[idx] {
					t.Fatalf("verdicts = %v, want %v", got, want)
				}
			}
		})
	}
}
