package trigger

import (
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func countRow() Row[fakePayload] {
	return Row[fakePayload]{ID: "count", Event: "Pre", Mode: "m", Action: Count}
}

func TestEngineCountBumpsEveryCall(t *testing.T) {
	t.Parallel()

	marks := newFakeMarkers()
	engine := Engine[fakePayload]{
		Rows: []Row[fakePayload]{countRow()}, Markers: marks, Sink: &fakeSink{},
		Facts: countingFacts{calls: new(int)},
	}
	payloads := []fakePayload{{tool: "Read"}, {tool: "Edit"}, {tool: "Read", agent: "sub"}}
	if err := engine.Run("m", payloads); err != nil {
		t.Fatal(err)
	}
	if marks.calls["main"] != 2 || len(marks.calls) != 2 {
		t.Fatalf("calls = %v, want main 2 and one subagent", marks.calls)
	}
}

func remindRow() Row[fakePayload] {
	return Row[fakePayload]{
		ID: "r", Event: "Pre", Mode: "m", Frequency: BlockThenRemind,
		Action: Deny, Window: 5 * time.Minute, Calls: 3,
		Requires: Requires{Language: language.Go},
		Key:      func(in fakePayload) string { return in.text },
		Produce:  text("blocked"),
		Remind: func(fakePayload) (Emission, error) {
			return Emission{Text: "reminder"}, nil
		},
	}
}

func TestEngineRemindZeroWindowDefaults(t *testing.T) {
	t.Parallel()

	row := remindRow()
	row.Window, row.Calls = 0, 0
	sink := &fakeSink{}
	engine := Engine[fakePayload]{
		Rows: []Row[fakePayload]{row}, Markers: newFakeMarkers(), Sink: sink,
		Facts: countingFacts{calls: new(int)},
		Modes: map[string]hookcfg.Mode{"r": ""},
	}
	payloads := []fakePayload{{text: "x"}, {text: "x"}, {text: "x"}}
	if err := engine.Run("m", payloads); err != nil {
		t.Fatal(err)
	}
	assertStrings(t, "deny", sink.deny, []string{"blocked"})
	assertStrings(t, "adds", sink.adds, nil)
}

func TestEngineBlockThenRemind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		setting  hookcfg.Mode
		payloads []fakePayload
		wantDeny []string
		wantAdds []string
	}{
		{
			name:     "first call is denied and the repeat passes",
			payloads: []fakePayload{{text: "x"}, {text: "x"}},
			wantDeny: []string{"blocked"},
		},
		{
			name:     "three more calls remind",
			payloads: []fakePayload{{text: "x"}, {text: "x"}, {text: "x"}, {text: "x"}},
			wantDeny: []string{"blocked"},
			wantAdds: []string{"reminder"},
		},
		{
			name:     "a different intent is denied on its own",
			payloads: []fakePayload{{text: "x"}, {text: "y"}},
			wantDeny: []string{"blocked", "blocked"},
		},
		{
			name:     "another agent is independent",
			payloads: []fakePayload{{text: "x"}, {text: "x", agent: "sub"}},
			wantDeny: []string{"blocked", "blocked"},
		},
		{
			name:     "nudge downgrades the block to context",
			setting:  hookcfg.ModeNudge,
			payloads: []fakePayload{{text: "x"}},
			wantAdds: []string{"blocked"},
		},
		{
			name:     "off denies nothing",
			setting:  hookcfg.ModeOff,
			payloads: []fakePayload{{text: "x"}, {text: "x"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			sink := &fakeSink{}
			engine := Engine[fakePayload]{
				Rows:    []Row[fakePayload]{countRow(), remindRow()},
				Markers: newFakeMarkers(), Sink: sink,
				Facts: countingFacts{calls: new(int)},
				Modes: map[string]hookcfg.Mode{"r": testCase.setting},
			}
			if err := engine.Run("m", testCase.payloads); err != nil {
				t.Fatal(err)
			}
			assertStrings(t, "deny", sink.deny, testCase.wantDeny)
			assertStrings(t, "adds", sink.adds, testCase.wantAdds)
		})
	}
}

func TestEngineRemindGroupSiblingFollowsTheClaim(t *testing.T) {
	t.Parallel()

	blocker := remindRow()
	blocker.Group = "g"
	sibling := Row[fakePayload]{
		ID: "s", Event: "Pre", Mode: "m", Group: "g", Produce: text("sibling"),
	}
	sink := &fakeSink{}
	engine := Engine[fakePayload]{
		Rows: []Row[fakePayload]{blocker, sibling}, Markers: newFakeMarkers(), Sink: sink,
		Facts: countingFacts{calls: new(int)},
		Modes: map[string]hookcfg.Mode{"r": "", "s": ""},
	}
	if err := engine.Run("m", []fakePayload{{text: "x"}, {text: "x"}}); err != nil {
		t.Fatal(err)
	}
	assertStrings(t, "deny", sink.deny, []string{"blocked"})
	assertStrings(t, "adds", sink.adds, []string{"sibling"})
}
