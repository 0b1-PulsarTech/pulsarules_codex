//go:build unix

package process

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func pidAlive(pid int) bool {
	return !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}

func parsePID(t *testing.T, stdout string) int {
	t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(stdout))
	if err != nil || pid <= 1 {
		t.Fatalf("stdout %q is not a child pid: %v", stdout, err)
	}
	t.Cleanup(func() {
		if pidAlive(pid) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	return pid
}

func waitDead(pid int) bool {
	const settle = 2 * time.Second
	timeout := time.After(settle)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for pidAlive(pid) {
		select {
		case <-timeout:
			return false
		case <-ticker.C:
		}
	}
	return true
}

func TestOnPath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		binary string
		want   bool
	}{
		{"present binary", "sh", true},
		{"missing binary", "pulsarules-missing-binary-p235", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := OnPath(testCase.binary); got != testCase.want {
				t.Fatalf("OnPath(%q) = %v, want %v", testCase.binary, got, testCase.want)
			}
		})
	}
}

func TestRun_NormalExitKillsBackgroundChild(t *testing.T) {
	t.Parallel()

	const budget = 2 * time.Second

	start := time.Now()
	result, err := Run(context.Background(), Command{
		Name: "sh", Args: []string{"-c", "sleep 301 & echo $!"},
	})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	pid := parsePID(t, result.Stdout)
	if elapsed > budget {
		t.Errorf("Run took %v, want it to return at exit, not at the pipe wait delay", elapsed)
	}
	if !waitDead(pid) {
		t.Errorf("background child %d survived a normal exit", pid)
	}
}

func TestStream_NormalExitKillsBackgroundChild(t *testing.T) {
	t.Parallel()

	const budget = 2 * time.Second

	start := time.Now()
	result, err := Stream(context.Background(), Command{
		Name: "sh", Args: []string{"-c", "sleep 303 & echo $!"},
	}, Sink{TailBytes: 64})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	pid := parsePID(t, result.Tail)
	if elapsed > budget {
		t.Errorf("Stream took %v, want it to return at exit", elapsed)
	}
	if !waitDead(pid) {
		t.Errorf("background child %d survived a normal exit", pid)
	}
}
