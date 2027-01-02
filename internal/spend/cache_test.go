package spend

import (
	"slices"
	"strings"
	"testing"
)

func TestCacheRows(t *testing.T) {
	t.Parallel()

	call := func(thread string, fresh, read int64) Turn {
		return Turn{Session: "s", Thread: thread, Tokens: Tokens{Input: fresh, CacheRead: read}}
	}
	idle := call("a", 0, 0)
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
		{
			name:  "a turn with no usage is no loss",
			turns: []Turn{call("a", 1000, 0), call("a", 100, 1000), idle, call("a", 100, 1100)},
			want:  CacheRow{Session: "s", Calls: 3, Fresh: 1200, Read: 2100},
		},
		{
			name:  "a turn with no usage hides no loss",
			turns: []Turn{call("a", 1000, 90000), idle, call("a", 91000, 0)},
			want:  CacheRow{Session: "s", Calls: 2, Losses: 1, Fresh: 92000, Read: 90000},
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

func TestWriteCache(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rows []CacheRow
		want string
	}{
		{name: "nothing matched", want: "no model call matched this project\n"},
		{
			name: "one session", rows: []CacheRow{{Session: "s", Calls: 2, Fresh: 10, Read: 4}},
			want: "s calls=2 losses=0 fresh/call=5 read/call=2\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			if err := WriteCache(&out, testCase.rows); err != nil || out.String() != testCase.want {
				t.Errorf("WriteCache() = %q, %v, want %q", out.String(), err, testCase.want)
			}
		})
	}
}
