package trigger

import (
	"slices"
	"testing"
)

func TestEngine_BlockingEmission(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		emission Emission
		wantAdds []string
		wantDeny []string
	}{
		{
			name: "plain text is context", emission: Emission{Text: "note"},
			wantAdds: []string{"note"},
		},
		{
			name:     "a blocking emission is a denial",
			emission: Emission{Text: "fix it", Block: true},
			wantDeny: []string{"fix it"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sink := &fakeSink{}
			engine := Engine[fakePayload]{
				Rows: []Row[fakePayload]{{
					ID: "a", Event: "SubagentStop", Mode: "m",
					Produce: func(fakePayload) (Emission, error) { return testCase.emission, nil },
				}},
				Facts: countingFacts{calls: new(int)}, Markers: newFakeMarkers(), Sink: sink,
			}

			if err := engine.Run("m", []fakePayload{{}}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			addsOK := slices.Equal(sink.adds, testCase.wantAdds)
			if !addsOK || !slices.Equal(sink.deny, testCase.wantDeny) {
				t.Errorf("adds=%v deny=%v, want adds=%v deny=%v",
					sink.adds, sink.deny, testCase.wantAdds, testCase.wantDeny)
			}
		})
	}
}

func TestWiringOf_RowClaudeOnly(t *testing.T) {
	t.Parallel()

	rows := []Row[fakePayload]{
		{ID: "a", Event: "SubagentStop", Mode: "subagent-stop", ClaudeOnly: true, Timeout: 90},
	}

	got := WiringOf(rows)

	want := []Wiring{{Event: "SubagentStop", Mode: "subagent-stop", Timeout: 90, ClaudeOnly: true}}
	if !slices.Equal(got, want) {
		t.Errorf("WiringOf = %+v, want %+v", got, want)
	}
}
