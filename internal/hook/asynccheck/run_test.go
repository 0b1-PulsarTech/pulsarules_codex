package asynccheck

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

const namingReport = "\nGovernance checks:\n  [warning] naming: 1 finding(s)\n    a.go:1 x\n"

func TestRunner_Run(t *testing.T) {
	t.Parallel()

	job := Job{
		Session: "s1", Agent: "agent-a", Language: "go", Skill: "go-style",
		ProjectDir: "/repo", Files: []string{"/repo/a.go", "/repo/b.go", "/repo/c.go"},
	}
	finding := func(file string) []eventlog.Event {
		return eventlog.NewFindings(nil, eventlog.Report{
			File: file, Language: "go", Skill: "go-style", Text: namingReport,
		})
	}
	testCases := []struct {
		name   string
		report func(file string) review.Findings
		want   []eventlog.Event
	}{
		{
			name:   "findings are written back as events",
			report: func(string) review.Findings { return review.Findings{Text: namingReport, Total: 1} },
			want: slices.Concat(
				finding("/repo/a.go"),
				finding("/repo/b.go"),
				finding("/repo/c.go"),
			),
		},
		{
			name:   "a clean run writes nothing",
			report: func(string) review.Findings { return review.Findings{} },
		},
		{
			name: "only the files with findings count",
			report: func(file string) review.Findings {
				if file == "/repo/b.go" {
					return review.Findings{Text: namingReport, Total: 1}
				}
				return review.Findings{}
			},
			want: finding("/repo/b.go"),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			log := eventlog.Log{Dir: t.TempDir()}
			runner := Runner{
				Log: log, Timeout: time.Minute,
				Review: func(_, file string) review.Findings { return testCase.report(file) },
			}
			if err := runner.Run(job); err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			if got := log.Read("s1", "agent-a"); !slices.Equal(got, testCase.want) {
				t.Fatalf("events = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestRunner_RunStopsAtTheTimeout(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		log := eventlog.Log{Dir: t.TempDir()}
		runner := Runner{
			Log: log, Timeout: 90 * time.Second,
			Review: func(_, file string) review.Findings {
				if file == "/repo/slow.go" {
					<-release
				}
				return review.Findings{Text: namingReport, Total: 1}
			},
		}
		job := Job{
			Session: "s1", Language: "go", ProjectDir: "/repo",
			Files: []string{"/repo/a.go", "/repo/slow.go", "/repo/never.go"},
		}

		start := time.Now()
		if err := runner.Run(job); err != nil {
			t.Fatalf("Run() error = %v", err)
		}
		if elapsed := time.Since(start); elapsed != 90*time.Second {
			t.Fatalf("Run() took %v, want the 90s budget", elapsed)
		}
		if got := log.Read("s1", ""); len(got) != 1 {
			t.Fatalf("events = %+v, want only the file that finished", got)
		}
	})
}

func TestJob_RoundTrip(t *testing.T) {
	t.Parallel()

	job := Job{
		Session: "s1", Agent: "a", Language: "go", Skill: "go-style",
		ProjectDir: "/repo", Files: []string{"/repo/a.go"},
	}
	body, err := job.Encode()
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	got, err := Decode(string(body))
	if err != nil || got.Session != job.Session || !slices.Equal(got.Files, job.Files) {
		t.Fatalf("Decode() = %+v, %v; want %+v", got, err, job)
	}
	if _, err = Decode("{"); err == nil {
		t.Fatal("Decode() of garbage succeeded")
	}
}

func TestRunner_RunLogsOnlyNewFindings(t *testing.T) {
	t.Parallel()

	job := Job{
		Session: "s1", Language: "go", Skill: "go-style", ProjectDir: "/repo",
		Files: []string{"pkg/a.go", "pkg/b.go"},
	}
	log := eventlog.Log{Dir: t.TempDir()}
	var reviewed []string
	runner := Runner{
		Log: log, Timeout: time.Minute,
		Review: func(_, file string) review.Findings {
			reviewed = append(reviewed, file)
			return review.Findings{Text: namingReport, Total: 1}
		},
	}
	for range 3 {
		if err := runner.Run(job); err != nil {
			t.Fatalf("Run() error = %v", err)
		}
	}
	if got := len(log.Read("s1", "")); got != len(job.Files) {
		t.Fatalf("events = %d after 3 runs over the same findings, want %d", got, len(job.Files))
	}
	if want := []string{"/repo/pkg/a.go", "/repo/pkg/b.go"}; !slices.Equal(reviewed[:2], want) {
		t.Fatalf("reviewed = %v, want project-joined %v", reviewed[:2], want)
	}
}
