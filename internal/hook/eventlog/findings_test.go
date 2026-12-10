package eventlog

import (
	"slices"
	"testing"
)

func TestNewFindings(t *testing.T) {
	t.Parallel()

	report := Report{
		File: "pkg/a.go", Language: "go", Skill: "go-style",
		Text: "  pkg/a.go:3 [naming] receiver name x\n",
	}
	first := NewFindings(nil, report)
	if len(first) != 1 || first[0].Key == "" || first[0].Rule != "naming" {
		t.Fatalf("first report = %+v, want one keyed naming finding", first)
	}
	moved := report
	moved.Text = "  pkg/a.go:9 [naming] receiver name x\n"
	other := report
	other.File = "pkg/b.go"
	changed := report
	changed.Text = "  pkg/a.go:3 [naming] receiver name y\n"
	testCases := []struct {
		name   string
		report Report
		want   int
	}{
		{name: "the same finding on a shifted line is not new", report: moved},
		{name: "the same text in another file is new", report: other, want: 1},
		{name: "another message of the rule is new", report: changed, want: 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := len(NewFindings(first, testCase.report)); got != testCase.want {
				t.Fatalf("NewFindings() = %d events, want %d", got, testCase.want)
			}
		})
	}
	if again := NewFindings(nil, report); !slices.Equal(first, again) {
		t.Fatalf("NewFindings() is not stable: %+v vs %+v", first, again)
	}
}
