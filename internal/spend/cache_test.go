package spend

import (
	"slices"
	"testing"
)

func TestCacheRows(t *testing.T) {
	t.Parallel()

	call := func(thread string, fresh, read int64) Turn {
		return Turn{Session: "s", Thread: thread, Tokens: Tokens{Input: fresh, CacheRead: read}}
	}
	testCases := []struct {
		name  string
		turns []Turn
		want  CacheRow
	}{
		{
			name:  "a prefix that stays",
			turns: []Turn{call("a", 1000, 0), call("a", 100, 1000), call("a", 100, 1100)},
			want:  CacheRow{Session: "s", Calls: 3, Fresh: 1200, Read: 2100},
		},
		{
			name:  "a prefix that moved",
			turns: []Turn{call("a", 1000, 0), call("a", 900, 200), call("a", 100, 1100)},
			want:  CacheRow{Session: "s", Calls: 3, Losses: 1, Fresh: 2000, Read: 1300},
		},
		{
			name:  "the first call of a subagent is no loss",
			turns: []Turn{call("a", 1000, 0), call("b", 500, 0), call("a", 100, 1000)},
			want:  CacheRow{Session: "s", Calls: 3, Fresh: 1600, Read: 1000},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := CacheRows(testCase.turns); !slices.Equal(got, []CacheRow{testCase.want}) {
				t.Errorf("CacheRows() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
