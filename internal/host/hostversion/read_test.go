package hostversion

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRead(t *testing.T) {
	testCases := []struct {
		name    string
		command string
		want    string
	}{
		{name: "what the command prints", command: "fakehost", want: "2.1.300 --version\n"},
		{name: "a failing command", command: "brokenhost"},
		{name: "no such command", command: "absenthost"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			bin := t.TempDir()
			for name, script := range map[string]string{
				"fakehost": `echo "2.1.300 $1"`, "brokenhost": "echo 1.0.0; exit 1",
			} {
				body := []byte("#!/bin/sh\n" + script + "\n")
				if err := os.WriteFile(filepath.Join(bin, name), body, 0o700); err != nil {
					t.Fatalf("write: %v", err)
				}
			}
			t.Setenv("PATH", bin)

			if got := Read(t.Context(), testCase.command); got != testCase.want {
				t.Errorf("Read = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRead_ChildHoldingTheOutputEndsAtTheDeadline(t *testing.T) {
	bin := t.TempDir()
	body := []byte("#!/bin/sh\n/bin/sleep 8\necho 2.1.300\n")
	if err := os.WriteFile(filepath.Join(bin, "stuckhost"), body, 0o700); err != nil {
		t.Fatalf("write: %v", err)
	}
	t.Setenv("PATH", bin)

	const deadline, tooLong = 200 * time.Millisecond, 5 * time.Second
	ctx, cancel := context.WithTimeout(t.Context(), deadline)
	defer cancel()
	began := time.Now()
	got := Read(ctx, "stuckhost")
	if elapsed := time.Since(began); got != "" || elapsed > tooLong {
		t.Errorf("Read = %q after %v, want nothing at the deadline", got, elapsed)
	}
}
