package gatecfg

import (
	"testing"
	"time"
)

func TestEntrySettings(t *testing.T) {
	t.Parallel()

	none, yes := 0, true
	no := false
	defaults := Settings{
		Parallel: 4, Timeout: 20 * time.Minute, FlakeReruns: 1, FailOn: "info",
		RequireTools: true, Leak: "required", Validate: "auto",
		MergeStrategy: "rebase", MergeMessage: ":volcano: Merge branch '{branch}'",
		RemoveWorktree: true,
	}
	testCases := []struct {
		name  string
		entry Entry
		want  func(Settings) Settings
	}{
		{"unset keeps every default", Entry{}, func(got Settings) Settings { return got }},
		{
			"fail only at warning",
			Entry{Governance: GovernanceEntry{FailOn: "warning"}},
			func(got Settings) Settings { got.FailOn = "warning"; return got },
		},
		{
			"explicit zero reruns and false switches survive",
			Entry{
				FlakeReruns: &none,
				Governance:  GovernanceEntry{RequireTools: &no},
				Merge:       MergeEntry{RemoveWorktree: &no},
			},
			func(got Settings) Settings {
				got.FlakeReruns, got.RequireTools, got.RemoveWorktree = 0, false, false
				return got
			},
		},
		{
			"own message, target and timeout",
			Entry{
				Target: "trunk", Timeout: "90s",
				Merge: MergeEntry{Message: "merge {branch}", RemoveWorktree: &yes},
			},
			func(got Settings) Settings {
				got.Target, got.Timeout, got.MergeMessage = "trunk", 90*time.Second, "merge {branch}"
				return got
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, want := testCase.entry.Settings(), testCase.want(defaults)
			if got != want {
				t.Fatalf("Settings() = %+v, want %+v", got, want)
			}
		})
	}
}
