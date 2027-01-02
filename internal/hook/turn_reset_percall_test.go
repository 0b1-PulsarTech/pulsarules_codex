package hook

import (
	"fmt"
	"testing"
)

func TestTurnReset_PerCallHosts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		dialect string
		payload func(session, input string) []byte
	}{
		{"antigravity", "antigravity", antigravityPayload},
		{"opencode before its dialect", "", func(session, input string) []byte {
			return fmt.Appendf(nil, `{"session_id":%q,"prompt":%q,"per_call":true}`, session, input)
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			disp, _ := dispatchCapture(Deps{Dialect: testCase.dialect})
			session := uniqueSessionID(t)
			tracker := newSessionTracker(session)

			_ = disp.Dispatch("user-prompt", testCase.payload(session, "first request"))
			tracker.MarkTurn("pre-edit")
			_ = disp.Dispatch("user-prompt", testCase.payload(session, "first request"))
			if !tracker.TurnHas("pre-edit") {
				t.Fatal("same input reset the turn markers")
			}
			_ = disp.Dispatch("user-prompt", testCase.payload(session, "second request"))
			if tracker.TurnHas("pre-edit") {
				t.Fatal("changed input kept the turn markers")
			}
		})
	}
}

func TestTurnReset_ClaudeResetsEveryPrompt(t *testing.T) {
	t.Parallel()

	disp, _ := dispatchCapture(Deps{})
	session := uniqueSessionID(t)
	tracker := newSessionTracker(session)
	payload := fmt.Appendf(nil, `{"session_id":%q,"prompt":"continue"}`, session)

	_ = disp.Dispatch("user-prompt", payload)
	tracker.MarkTurn("pre-edit")
	_ = disp.Dispatch("user-prompt", payload)
	if tracker.TurnHas("pre-edit") {
		t.Fatal("a repeated claude prompt kept the turn markers")
	}
}
