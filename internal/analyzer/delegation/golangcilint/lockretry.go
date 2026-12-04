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
		if !isBusy(result, err) {
			break
		}
		analyzer.pause(lockRetryWait)
		result, err = analyzer.runOnce(projectDir, args)
	}
	return result, err
}

func isBusy(result process.Result, cmdErr error) bool {
	outcome, code := command.Classify(cmdErr, lintExitCodes())
	return cutShort(outcome, code) && waitedForLock(result)
}

func lintExitCodes() []int {
	const (
		issuesFound    = 1
		errorWasLogged = 7 // pkg/exitcodes: "ran fine, found something", not a failure
	)
	return []int{issuesFound, errorWasLogged}
}
