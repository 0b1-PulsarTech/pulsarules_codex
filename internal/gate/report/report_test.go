package report

import (
	"testing"
	"time"
)

func TestReport_ExitCode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		statuses []Status
		want     int
		verdict  string
	}{
		{"all pass", []Status{Pass, Skip}, 0, "pass"},
		{"flaky still passes", []Status{Pass, Flaky}, 0, "pass"},
		{"a failure", []Status{Pass, Fail}, 1, "fail"},
		{"a missing tool", []Status{Pass, Unavailable}, 2, "incomplete"},
		{"an untrusted step", []Status{Untrusted, Pass}, 2, "incomplete"},
		{"incomplete outranks fail", []Status{Fail, Unavailable}, 2, "incomplete"},
		{"empty plan", nil, 0, "pass"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var rep Report
			for _, status := range testCase.statuses {
				rep.Steps = append(rep.Steps, Step{ID: "step", Status: status})
			}
			if got := rep.ExitCode(); got != testCase.want {
				t.Errorf("ExitCode() = %d, want %d", got, testCase.want)
			}
			if got := rep.Verdict(); got != testCase.verdict {
				t.Errorf("Verdict() = %q, want %q", got, testCase.verdict)
			}
		})
	}
}

func sampleReport() Report {
	return Report{
		Project: "demo", Branch: "feat/x", Target: "main", Range: "main..HEAD",
		Base: "aaa111", Head: "bbb222", MemoryCap: "not enforced (no systemd user manager)",
		Scope: "changed",
		Steps: []Step{
			{
				ID: "go-build", Kind: "build", Source: "default", Dir: ".", Status: Pass,
				Duration: 1500 * time.Millisecond, Summary: "ok",
			},
			{
				ID: "go-test", Kind: "test", Source: "default", Dir: ".", Status: Flaky,
				Reruns: 1, Duration: 2 * time.Second, Summary: "1 package flaked: a/b",
			},
			{
				ID: "governance", Kind: "governance", Source: "builtin", Dir: ".",
				Status: Fail, Exit: 1, Duration: 3 * time.Second,
				Summary: "2 findings at or above info", Log: ".git/gate/governance.log",
				Tail: "line one\nline two",
			},
		},
	}
}

func TestReport_Text(t *testing.T) {
	t.Parallel()

	want := `PASS        go-build    1.5s  ok
FLAKY       go-test     2s  1 package flaked: a/b
FAIL        governance  3s  2 findings at or above info
    log: .git/gate/governance.log
    | line one
    | line two
memory cap: not enforced (no systemd user manager)
governance scope: changed
verdict: fail
`
	if got := sampleReport().Text(); got != want {
		t.Errorf("Text() =\n%s\nwant\n%s", got, want)
	}
}

func TestReport_JSON(t *testing.T) {
	t.Parallel()

	want := `{
  "version": 1,
  "project": "demo",
  "branch": "feat/x",
  "target": "main",
  "range": "main..HEAD",
  "base": "aaa111",
  "head": "bbb222",
  "memory_cap": "not enforced (no systemd user manager)",
  "scope": "changed",
  "steps": [
    {
      "id": "go-build",
      "kind": "build",
      "source": "default",
      "dir": ".",
      "status": "pass",
      "exit": 0,
      "reruns": 0,
      "duration_ms": 1500,
      "summary": "ok"
    },
    {
      "id": "go-test",
      "kind": "test",
      "source": "default",
      "dir": ".",
      "status": "flaky",
      "exit": 0,
      "reruns": 1,
      "duration_ms": 2000,
      "summary": "1 package flaked: a/b"
    },
    {
      "id": "governance",
      "kind": "governance",
      "source": "builtin",
      "dir": ".",
      "status": "fail",
      "exit": 1,
      "reruns": 0,
      "duration_ms": 3000,
      "summary": "2 findings at or above info",
      "log": ".git/gate/governance.log"
    }
  ],
  "verdict": "fail"
}
`
	got, err := sampleReport().JSON()
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}
	if string(got) != want {
		t.Errorf("JSON() =\n%s\nwant\n%s", got, want)
	}
}
