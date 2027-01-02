package marker

import (
	"crypto/rand"
	"testing"
)

func TestReminders_Release(t *testing.T) {
	t.Parallel()

	scope := Scope{Root: "/work", File: "a.go", Analyzer: "size"}
	gone, kept := Mark{Scope: scope, Rest: "gone"}, Mark{Scope: scope, Rest: "kept"}
	testCases := []struct {
		name     string
		agent    string
		judged   []Scope
		want     bool
		wantTold [2]bool
	}{
		{
			name: "a gone finding", agent: "main", judged: []Scope{scope}, want: true,
			wantTold: [2]bool{false, true},
		},
		{
			name:  "a scope this run did not judge",
			agent: "main",
			judged: []Scope{
				{Root: "/work", File: "b.go", Analyzer: "size"},
			},
			wantTold: [2]bool{true, true},
		},
		{
			name:     "another agent",
			agent:    "sub",
			judged:   []Scope{scope},
			wantTold: [2]bool{true, true},
		},
		{name: "nothing judged", agent: "main", wantTold: [2]bool{true, true}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store := Reminders{Session: "told-" + rand.Text()}
			t.Cleanup(func() { store.remove(func(string) bool { return true }) })
			store.Tell("main", gone)
			store.Tell("main", kept)
			got := store.Release(testCase.agent, testCase.judged, []Mark{kept})
			told := [2]bool{store.Told("main", gone), store.Told("main", kept)}
			if got != testCase.want || told != testCase.wantTold {
				t.Errorf(
					"Release() = %v, told = %v, want %v, %v",
					got,
					told,
					testCase.want,
					testCase.wantTold,
				)
			}
		})
	}
}
