package hook

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/asynccheck"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func spawnCheck(job asynccheck.Job) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate the binary: %w", err)
	}
	return asynccheck.Spawn(exe, job)
}

func runAsyncCheck(encoded, stateDir string, file func(dir, file string) review.Findings) error {
	const asyncCheckTimeout = 2 * time.Minute
	if encoded == "" {
		return errors.New("async check: no job given")
	}
	job, err := asynccheck.Decode(encoded)
	if err != nil {
		return err
	}
	return asynccheck.Runner{
		Log: eventlog.Log{Dir: stateDir}, Review: file, Timeout: asyncCheckTimeout,
	}.Run(job)
}
