package eventlog

import (
	"reflect"
	"testing"
)

func TestCount(t *testing.T) {
	t.Parallel()

	events := []Event{
		{Kind: KindEdit, Language: "go", Lines: 10},
		{Kind: KindEdit, Language: "go", Lines: 5},
		{Kind: KindEdit, Language: "dart", Lines: 99},
		{Kind: KindFinding, Language: "go", Rule: "naming"},
		{Kind: KindFinding, Language: "go", Rule: "naming"},
		{Kind: KindFinding, Language: "go", Rule: "file-size"},
		{Kind: KindFinding, Language: "dart", Rule: "naming"},
	}
	want := Counts{
		Edits:    2,
		Lines:    15,
		Findings: 3,
		Rules:    map[string]int{"naming": 2, "file-size": 1},
	}
	if got := Count(events, "go"); !reflect.DeepEqual(got, want) {
		t.Fatalf("Count(go) = %+v, want %+v", got, want)
	}
}

func TestCounts_Repeated(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		rules     map[string]int
		want      string
		wantTimes int
	}{
		{name: "none"},
		{name: "once is not repeated", rules: map[string]int{"naming": 1}},
		{name: "twice", rules: map[string]int{"naming": 2}, want: "naming", wantTimes: 2},
		{
			name: "the most reported wins, ties by name",
			rules: map[string]int{
				"b-rule": 3,
				"a-rule": 3,
				"c-rule": 2,
			},
			want:      "a-rule",
			wantTimes: 3,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rule, times := Counts{Rules: testCase.rules}.Repeated()
			if rule != testCase.want || times != testCase.wantTimes {
				t.Fatalf(
					"Repeated() = %q, %d; want %q, %d",
					rule,
					times,
					testCase.want,
					testCase.wantTimes,
				)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	t.Parallel()

	logs := [][]Event{
		{
			{Kind: KindEdit, Language: "go", Lines: 10},
			{Kind: KindFinding, Language: "go", Rule: "naming", Skill: "go-style"},
			{Kind: KindDeny, Language: "go", Skill: "go-style", Reason: "escalation"},
			{Kind: KindSkillLoad, Skill: "go-style"},
		},
		{
			{Kind: KindEdit, Language: "go", Lines: 5},
			{Kind: KindDeny, Skill: "commits", Reason: "command"},
			{Kind: KindSkillLoad, Skill: "build"},
		},
	}
	want := Summary{
		Edits:    map[string]Edited{"go": {Count: 2, Lines: 15}},
		Findings: map[string]int{"naming": 1},
		Denies:   2, Loads: 2, DeniedSkills: 2, Converted: 1,
	}
	if got := Summarize(logs); !reflect.DeepEqual(got, want) {
		t.Fatalf("Summarize() = %+v, want %+v", got, want)
	}
}

func TestSummarize_LoadBeforeDenyDoesNotConvert(t *testing.T) {
	t.Parallel()

	logs := [][]Event{{
		{Kind: KindSkillLoad, Skill: "go-style"},
		{Kind: KindDeny, Skill: "go-style", Reason: "escalation"},
	}}
	if got := Summarize(logs); got.DeniedSkills != 1 || got.Converted != 0 {
		t.Fatalf("Summarize() = %+v, want 1 denied skill, 0 converted", got)
	}
}

func TestSummarize_Loops(t *testing.T) {
	t.Parallel()

	logs := [][]Event{{
		{Kind: KindFailure, Key: "aa", Tool: "Bash"},
		{Kind: KindLoop, Key: "aa", Reason: LoopNote, Lines: 3},
		{Kind: KindLoop, Key: "aa", Reason: LoopSilent, Lines: 4},
		{Kind: KindLoop, Key: "aa", Reason: LoopSilent, Lines: 5},
		{Kind: KindLoop, Reason: LoopTurn},
	}}
	sum := Summarize(logs)
	got := [3]int{sum.LoopNotes, sum.LoopSilent, sum.TurnNotes}
	if want := [3]int{1, 2, 1}; got != want {
		t.Fatalf("notes, silent, turn = %v, want %v", got, want)
	}
}
