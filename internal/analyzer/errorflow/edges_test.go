package errorflow

import (
	"slices"
	"testing"
)

func TestParseEdges(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		entries      []string
		wantPaths    []string
		wantProblems int
	}{
		{name: "no entries"},
		{
			name:      "entries with a reason",
			entries:   []string{"a/b.dart  # edge: fetch", "c.ts # edge: browser api"},
			wantPaths: []string{"a/b.dart", "c.ts"},
		},
		{name: "path only", entries: []string{"a/b.dart"}, wantProblems: 1},
		{name: "empty reason", entries: []string{"a/b.dart  # edge: "}, wantProblems: 1},
		{name: "wrong marker", entries: []string{"a/b.dart  # why: fetch"}, wantProblems: 1},
		{
			name:         "good entry survives a bad one",
			entries:      []string{"bad", "a/b.dart  # edge: io"},
			wantPaths:    []string{"a/b.dart"},
			wantProblems: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			edges, problems := parseEdges(testCase.entries)
			if got := sortedKeys(
				edges,
			); !slices.Equal(got, testCase.wantPaths) &&
				len(got)+len(testCase.wantPaths) > 0 {
				t.Errorf("paths = %v, want %v", got, testCase.wantPaths)
			}
			if len(problems) != testCase.wantProblems {
				t.Errorf("problems = %v, want %d", problems, testCase.wantProblems)
			}
		})
	}
}
