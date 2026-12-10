//go:build linux

package process

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestSystemdArgs_PrefixesCommandWithMemoryCap(t *testing.T) {
	t.Parallel()

	name, args := systemdArgs(
		"go",
		[]string{"test", "./..."},
		capSpec{maxBytes: 1 << 30, unit: "acme-unit"},
	)
	if name != "systemd-run" {
		t.Errorf("name = %q, want systemd-run", name)
	}
	want := []string{
		"--user",
		"--scope",
		"-q",
		"--unit=acme-unit",
		"-p",
		"MemoryMax=1073741824",
		"-p",
		"MemorySwapMax=0",
		"--",
		"go",
		"test",
		"./...",
	}
	if !slices.Equal(args, want) {
		t.Errorf("args = %q, want %q", args, want)
	}
}

func TestRun_MemoryCapKillsAllocator(t *testing.T) {
	t.Parallel()

	if status := MemoryCap(1); !status.Enforced {
		t.Skipf("no systemd user manager: %s", status.Note)
	}
	const allocScript = `v=$(head -c 200000000 /dev/zero | tr '\0' a); echo ${#v}`
	command := Command{Name: "sh", Args: []string{"-c", allocScript}}

	free, err := Run(context.Background(), command)
	if err != nil || free.Stdout != "200000000\n" {
		t.Fatalf("uncapped control = %q, %v, want the allocation to succeed", free.Stdout, err)
	}

	command.MemoryMax = 64 << 20
	capped, err := Run(context.Background(), command)
	if err == nil {
		t.Fatalf("capped Run succeeded with stdout %q, want the allocator killed", capped.Stdout)
	}
}

func capWanted(t *testing.T) {
	t.Helper()
	if status := MemoryCap(1); !status.Enforced {
		t.Skipf("no systemd user manager: %s", status.Note)
	}
}

func TestRun_CappedNormalExitKillsBackgroundChild(t *testing.T) {
	t.Parallel()
	capWanted(t)

	result, err := Run(context.Background(), Command{
		Name: "sh", Args: []string{"-c", "sleep 305 & echo $!"}, MemoryMax: 1 << 30,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	pid := parsePID(t, result.Stdout)
	if !result.Cap.Enforced {
		t.Errorf("Cap = %+v, want enforced", result.Cap)
	}
	if !waitDead(pid) {
		t.Errorf("background child %d survived a capped normal exit", pid)
	}
}

func TestRun_CappedTimeoutKillsSetsidGrandchild(t *testing.T) {
	t.Parallel()
	capWanted(t)

	result, err := Run(context.Background(), Command{
		Name:      "sh",
		Args:      []string{"-c", "setsid sleep 307 & echo $!; sleep 60"},
		Timeout:   500 * time.Millisecond,
		MemoryMax: 1 << 30,
	})
	if err == nil {
		t.Fatal("Run: expected a timeout error")
	}
	pid := parsePID(t, result.Stdout)
	if !waitDead(pid) {
		t.Errorf("setsid grandchild %d escaped the capped timeout kill", pid)
	}
}

func TestRun_UncappedWithoutSystemdFailsUnlessAllowed(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	command := Command{Name: "/bin/sh", Args: []string{"-c", "echo hi"}, MemoryMax: 1 << 30}
	if _, err := Run(context.Background(), command); !errors.Is(err, ErrCapUnavailable) {
		t.Errorf("Run err = %v, want ErrCapUnavailable", err)
	}
	if _, err := Stream(context.Background(), command, Sink{TailBytes: 8}); !errors.Is(
		err, ErrCapUnavailable,
	) {
		t.Errorf("Stream err = %v, want ErrCapUnavailable", err)
	}

	command.AllowUncapped = true
	result, err := Run(context.Background(), command)
	if err != nil || result.Stdout != "hi\n" {
		t.Fatalf("allowed Run = %q, %v, want hi", result.Stdout, err)
	}
	if result.Cap.Enforced || result.Cap.Note == "" {
		t.Errorf("Run Cap = %+v, want unenforced with a note", result.Cap)
	}
	streamed, err := Stream(context.Background(), command, Sink{TailBytes: 8})
	if err != nil || streamed.Cap.Enforced || streamed.Cap.Note == "" {
		t.Errorf("Stream = %+v, %v, want unenforced with a note", streamed, err)
	}
}
