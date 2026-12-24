package hook

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/asynccheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func TestRunAsyncCheck(t *testing.T) {
	t.Parallel()

	job := asynccheck.Job{
		Session: "s1", Language: "go", Skill: "go-style", ProjectDir: "/repo",
		Files: []string{"/repo/a.go"},
	}
	body, err := job.Encode()
	if err != nil {
		t.Fatal(err)
	}
	const reported = "  [warning] naming: 1 finding(s)\n    a.go:1 x\n"
	report := func(string, string) review.Findings {
		return review.Findings{Text: reported, Total: 1}
	}
	testCases := []struct {
		name    string
		encoded string
		want    []eventlog.Event
		wantErr bool
	}{
		{
			name:    "findings land in the log",
			encoded: string(body),
			want: eventlog.NewFindings(nil, eventlog.Report{
				File: "/repo/a.go", Language: "go", Skill: "go-style", Text: reported,
			}),
		},
		{name: "no job is an error", wantErr: true},
		{name: "a garbled job is an error", encoded: "{", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			runErr := runAsyncCheck(testCase.encoded, dir, report)
			if (runErr != nil) != testCase.wantErr {
				t.Fatalf("runAsyncCheck() error = %v, want error %v", runErr, testCase.wantErr)
			}
			got := eventlog.Log{Dir: dir}.Read("s1", "")
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("events = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
