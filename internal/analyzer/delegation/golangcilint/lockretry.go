package golangcilint

import (
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

const (
	lockRetries   = 2
	lockRetryWait = 3 * time.Second
)

func (analyzer *Analyzer) run(projectDir string, args []string) (process.Result, error) {
	result, err := analyzer.runOnce(projectDir, args)
	for range lockRetries {
		if !analyzer.isBusy(result, err) {
			break
		}
		analyzer.pause(lockRetryWait)
		result, err = analyzer.runOnce(projectDir, args)
	}
	return result, err
}

func (analyzer *Analyzer) isBusy(result process.Result, cmdErr error) bool {
	// vxc holds no lock, so a silent kill there is a hang to report, not contention to wait out.
	if !analyzer.lint.hasLock() {
		return false
	}
	outcome, code := command.Classify(cmdErr, analyzer.lint.exitCodes())
	return cutShort(outcome, code) && waitedForLock(result)
}
