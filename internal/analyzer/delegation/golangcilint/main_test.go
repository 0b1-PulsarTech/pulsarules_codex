package golangcilint

import (
	"os"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}

func writeStub(t *testing.T, path, script string) {
	t.Helper()

	syscall.ForkLock.Lock()
	defer syscall.ForkLock.Unlock()
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatalf("write stub: %v", err)
	}
}

func withoutVXC() Selection {
	return Selection{VXCPath: "/nonexistent/vxc"}
}
