package hook

import (
	"sync"
	"testing"
)

func TestSessionTracker_OnceIsAtomic(t *testing.T) {
	testCases := []struct {
		name string
		once func(tracker *sessionTracker) bool
	}{
		{"once per turn", func(tracker *sessionTracker) bool {
			return tracker.OncePerTurn("gate")
		}},
		{"once per session", func(tracker *sessionTracker) bool {
			return tracker.OncePerSession("gate")
		}},
		{"first emission", func(tracker *sessionTracker) bool {
			return tracker.FirstEmission("gate", "same")
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			const workers = 32
			tracker := newSessionTracker("atomic-test")
			start := make(chan struct{})
			results := make(chan bool, workers)
			var group sync.WaitGroup
			for range workers {
				group.Go(func() {
					<-start
					results <- testCase.once(tracker)
				})
			}
			close(start)
			group.Wait()
			close(results)
			winners := 0
			for won := range results {
				if won {
					winners++
				}
			}
			if winners != 1 {
				t.Fatalf("winners = %d, want 1", winners)
			}
		})
	}
}
