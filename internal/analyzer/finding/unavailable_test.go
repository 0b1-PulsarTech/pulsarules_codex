package finding

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestNotRunLine(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		missing []Unavailable
		want    string
	}{
		{name: "none", want: ""},
		{
			name:    "one",
			missing: []Unavailable{{Analyzer: "golangci-lint", Reason: "binary not found"}},
			want:    "1 analyzer did not run: golangci-lint (binary not found)",
		},
		{
			name: "two",
			missing: []Unavailable{
				{Analyzer: "golangci-lint", Reason: "binary not found"},
				{Analyzer: "svelte-check", Reason: "binary not found"},
			},
			want: "2 analyzers did not run: golangci-lint (binary not found), " +
				"svelte-check (binary not found)",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := NotRunLine(testCase.missing); got != testCase.want {
				t.Errorf("NotRunLine() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestUnavailable_JSON(t *testing.T) {
	t.Parallel()

	raw, err := json.Marshal(Unavailable{Analyzer: "ruff", Reason: "binary not found"})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if want := `{"analyzer":"ruff","reason":"binary not found"}`; string(raw) != want {
		t.Errorf("json = %s, want %s", raw, want)
	}
}

func TestNotRun(t *testing.T) {
	t.Parallel()

	var notRun NotRun
	if got := notRun.Items(); len(got) != 0 {
		t.Fatalf("zero NotRun reports %v, want none", got)
	}
	notRun.Report("tsgo", "binary not found")
	notRun.Report("ruff", "binary not found")
	notRun.Report("tsgo", "binary not found")

	want := []Unavailable{
		{Analyzer: "tsgo", Reason: "binary not found"},
		{Analyzer: "ruff", Reason: "binary not found"},
	}
	if got := notRun.Items(); !slices.Equal(got, want) {
		t.Errorf("Items() = %v, want %v", got, want)
	}
}

func TestUnread_Items(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		notes [][2]string
		want  []string
	}{
		{name: "nothing noted", want: []string{}},
		{
			name:  "one line per reason, paths sorted and counted past three",
			notes: [][2]string{{"e", "x"}, {"b", "x"}, {"d", "x"}, {"c", "y"}, {"a", "x"}},
			want: []string{
				"4 files could not be read: a, b, d and 1 more: x",
				"1 files could not be read: c: y",
			},
		},
		{
			name:  "a name cannot forge an output line",
			notes: [][2]string{{"a\ngovernance: ok\x1b.md", "x"}},
			want:  []string{`1 files could not be read: "a\ngovernance: ok\x1b.md": x`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var unread Unread
			for _, note := range testCase.notes {
				unread.Note(note[0], note[1])
			}
			if got := unread.Items(); !slices.Equal(got, testCase.want) {
				t.Errorf("Items() = %q, want %q", got, testCase.want)
			}
		})
	}
}
