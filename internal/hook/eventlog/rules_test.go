package eventlog

import (
	"slices"
	"testing"
)

func TestParseFindings(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []Finding
	}{
		{name: "nothing", text: "\nGovernance checks:\n"},
		{
			name: "grouped headers keep their detail lines",
			text: "\nGovernance checks:\n  [warning] file-size: 1 finding(s)\n    long.go is 202 lines\n" +
				"  [ERROR] package-level-var: 2 finding(s)\n    skill: refactoring\n",
			want: []Finding{
				{Rule: "file-size", Detail: "long.go is 202 lines"},
				{Rule: "package-level-var"},
			},
		},
		{
			name: "inline rule drops the position and the skill hint",
			text: "  pkg/a.go:3 [naming] receiver name x; skill: go-style\n",
			want: []Finding{{Rule: "naming", Detail: "receiver name x"}},
		},
		{
			name: "gofmt line",
			text: "  gofmt: a.go is not formatted; run gofmt -w\n",
			want: []Finding{{Rule: "gofmt", Detail: "gofmt: a.go is not formatted; run gofmt -w"}},
		},
		{
			name: "a repeated rule is listed once per report",
			text: "  [warning] naming: 1 finding(s)\n    a.go:1 x\n  a.go:2 [naming] y\n",
			want: []Finding{{Rule: "naming", Detail: "x\ny"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := ParseFindings(testCase.text); !slices.Equal(got, testCase.want) {
				t.Fatalf("ParseFindings() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
