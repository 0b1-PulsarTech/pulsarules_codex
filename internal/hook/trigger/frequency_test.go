package trigger

import (
	"slices"
	"testing"
	"time"
)

func claimAll(frequency Frequency, calls []fakePayload) []bool {
	row := Row[fakePayload]{
		ID: "r", Frequency: frequency, Key: func(in fakePayload) string { return in.file },
	}
	claim := claimer[fakePayload]{markers: newFakeMarkers()}
	got := make([]bool, 0, len(calls))
	for _, in := range calls {
		got = append(got, claim.claim(row, in, in.text))
	}
	return got
}

func TestFrequency_Claim(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		frequency Frequency
		calls     []fakePayload
		want      []bool
	}{
		{"every call repeats", EveryCall, []fakePayload{{}, {}}, []bool{true, true}},
		{"once per session mutes", OncePerSession, []fakePayload{{}, {}}, []bool{true, false}},
		{"once per turn mutes", OncePerTurn, []fakePayload{{}, {}}, []bool{true, false}},
		{
			"once per content mutes identical text",
			OncePerContent,
			[]fakePayload{{text: "x"}, {text: "x"}},
			[]bool{true, false},
		},
		{
			"once per content speaks when the text changes",
			OncePerContent,
			[]fakePayload{{text: "x"}, {text: "y"}},
			[]bool{true, true},
		},
		{
			"once per content keyed by file keeps files apart",
			OncePerContent,
			[]fakePayload{{file: "a", text: "x"}, {file: "b", text: "x"}},
			[]bool{true, true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := claimAll(
				testCase.frequency,
				testCase.calls,
			); !slices.Equal(
				got,
				testCase.want,
			) {
				t.Errorf("claims = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFrequency_ClaimByAgentAndFile(t *testing.T) {
	t.Parallel()

	const fileA, fileB = "/work/acme/a.go", "/work/acme/b.go"
	testCases := []struct {
		name      string
		frequency Frequency
		calls     []fakePayload
		want      []bool
	}{
		{
			"same agent is muted",
			OncePerAgent,
			[]fakePayload{{agent: "a1"}, {agent: "a1"}},
			[]bool{true, false},
		},
		{
			"another agent speaks",
			OncePerAgent,
			[]fakePayload{{agent: "a1"}, {agent: "a2"}},
			[]bool{true, true},
		},
		{
			"main agent is apart from a subagent",
			OncePerAgent,
			[]fakePayload{{}, {agent: "a1"}},
			[]bool{true, true},
		},
		{
			"no agent ids degrades to the session",
			OncePerAgent,
			[]fakePayload{{}, {}},
			[]bool{true, false},
		},
		{
			"same file is muted",
			OncePerFile,
			[]fakePayload{{file: fileA}, {file: fileA}},
			[]bool{true, false},
		},
		{
			"another file speaks",
			OncePerFile,
			[]fakePayload{{file: fileA}, {file: fileB}},
			[]bool{true, true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := claimAll(
				testCase.frequency,
				testCase.calls,
			); !slices.Equal(
				got,
				testCase.want,
			) {
				t.Errorf("claims = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFrequency_ClaimWindow(t *testing.T) {
	t.Parallel()

	row := Row[fakePayload]{ID: "w", Frequency: OncePerWindow, Window: time.Minute}
	marks := newFakeMarkers()
	claim := claimer[fakePayload]{markers: marks}

	if claim.taken(row, fakePayload{}) {
		t.Fatal("taken before any claim")
	}
	if !claim.claim(row, fakePayload{}, "") {
		t.Fatal("first claim lost")
	}
	if !claim.taken(row, fakePayload{}) {
		t.Error("not taken inside the window")
	}
	if claim.claim(row, fakePayload{}, "") {
		t.Error("second claim won inside the window")
	}
	if marks.spans["w"] != time.Minute {
		t.Errorf("span passed = %v, want %v", marks.spans["w"], time.Minute)
	}
}
