package unchecked

import (

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

func (index calleeIndex) emptyOnFailure(file *syntax.File, use failures.EarlyUse) bool {
	namesakes := index.namesakes(file, use)
	for _, found := range namesakes {
		if !found.endsInError() || !found.failsEmpty(use.Position) {
			return false
		}
	}
	return len(namesakes) > 0
}

func (found declared) failsEmpty(position int) bool {
	hasFailure := false
	for _, outcome := range found.outcomes {
		last := len(outcome.Values) - 1
		if outcome.Values[last] == failures.ReturnAbsent {
			continue
		}
		if outcome.Values[position] != failures.ReturnAbsent {
			return false
		}
		// A body that never fails proves nothing about what a failure holds.
		hasFailure = true
	}
	return hasFailure
}
