//go:build !linux && !windows

package process

import (
	"os"
	"os/exec"
	"runtime"
)

func MemoryCap(maxBytes int64) CapStatus {
	if maxBytes <= 0 {
		return CapStatus{Enforced: true}
	}
	return CapStatus{Note: "no enforceable mechanism on " + runtime.GOOS}
}

func capArgs(name string, args []string, _ capSpec) (string, []string) { return name, args }

func newLimiter(_ *exec.Cmd, _ capSpec) limiter { return noLimiter() }

func noLimiter() limiter {
	return limiter{attach: func(*os.Process) error { return nil }, release: func() {}}
}
