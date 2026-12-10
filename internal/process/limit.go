package process

import (
	"crypto/rand"
	"os"
)

type CapStatus struct {
	Enforced bool
	Note     string
}

type limiter struct {
	attach  func(proc *os.Process) error
	release func()
}

type capSpec struct {
	maxBytes int64
	unit     string
}

func newCapSpec(maxBytes int64) capSpec {
	return capSpec{
		maxBytes: maxBytes,
		unit:     "pulsarules-" + rand.Text(),
	}
}
