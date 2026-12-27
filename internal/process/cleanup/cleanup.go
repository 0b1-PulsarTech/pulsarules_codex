package cleanup

import (
	"errors"
	"os"
	"os/signal"
	"syscall"
)

func OnSignal(clean func()) (release func()) {
	signals := make(chan os.Signal, 1)
	// A signal the process was started ignoring stays ignored: catching it would end nothing.
	for _, watched := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(watched) {
			signal.Notify(signals, watched)
		}
	}
	stop := watch(signals, clean, func(received os.Signal) {
		signal.Stop(signals)
		// Default handling is back, so the same signal now ends the process as it would have.
		if self, err := os.FindProcess(os.Getpid()); err == nil {
			_ = self.Signal(received)
		}
	})
	return func() {
		signal.Stop(signals)
		stop()
	}
}

func watch(signals <-chan os.Signal, clean func(), raise func(os.Signal)) func() {
	done := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		select {
		case received := <-signals:
			clean()
			raise(received)
		case <-done:
		}
	}()
	return func() {
		close(done)
		<-exited
		clean()
	}
}

func IsAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// Where a probe signal is unsupported the error is neither of these, so it counts as alive.
	err = proc.Signal(syscall.Signal(0))
	return !errors.Is(err, os.ErrProcessDone) && !errors.Is(err, syscall.ESRCH)
}
