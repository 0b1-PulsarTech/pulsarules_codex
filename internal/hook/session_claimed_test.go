package hook

import (
	"testing"
	"time"
)

func TestSessionTracker_ClaimedReadsWithoutConsuming(t *testing.T) {
	testCases := []struct {
		name    string
		claim   func(tracker *sessionTracker) bool
		claimed func(tracker *sessionTracker) bool
		other   func(tracker *sessionTracker) bool
	}{
		{
			"session",
			func(tracker *sessionTracker) bool { return tracker.OncePerSession("gate") },
			func(tracker *sessionTracker) bool { return tracker.SessionClaimed("gate") },
			func(tracker *sessionTracker) bool { return tracker.SessionClaimed("else") },
		},
		{
			"turn",
			func(tracker *sessionTracker) bool { return tracker.OncePerTurn("gate") },
			func(tracker *sessionTracker) bool { return tracker.TurnClaimed("gate") },
			func(tracker *sessionTracker) bool { return tracker.TurnClaimed("else") },
		},
		{
			"window",
			func(tracker *sessionTracker) bool { return tracker.OncePerWindow("gate", time.Hour) },
			func(tracker *sessionTracker) bool { return tracker.WindowClaimed("gate", time.Hour) },
			func(tracker *sessionTracker) bool { return tracker.WindowClaimed("else", time.Hour) },
		},
		{
			"emission",
			func(tracker *sessionTracker) bool { return tracker.FirstEmission("gate", "same") },
			func(tracker *sessionTracker) bool { return tracker.EmissionSeen("gate", "same") },
			func(tracker *sessionTracker) bool { return tracker.EmissionSeen("gate", "other") },
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			tracker := newSessionTracker("claimed-test")

			if testCase.claimed(tracker) {
				t.Fatal("claimed before any claim")
			}
			if !testCase.claim(tracker) {
				t.Fatal("first claim lost, the read consumed the gate")
			}
			if !testCase.claimed(tracker) || testCase.other(tracker) {
				t.Error("claimed read does not match the claim made")
			}
		})
	}
}
