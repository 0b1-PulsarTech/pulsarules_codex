package report

import "testing"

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
  "stage": "release",
  "stage_origin": "flag",
  "stage_args": "go-test -race -count=1",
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
