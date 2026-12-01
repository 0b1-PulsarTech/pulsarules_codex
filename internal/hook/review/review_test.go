package review

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestWithin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		blocks       bool
		wantFinished bool
	}{
		{name: "inside the budget", wantFinished: true},
		{name: "past the budget", blocks: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				release := make(chan struct{})
				defer close(release)

				got, finished := Within(2*time.Second, func() Findings {
					if testCase.blocks {
						<-release
					}
					return Findings{Text: "found", Total: 1}
				})

				if finished != testCase.wantFinished {
					t.Fatalf("finished = %v, want %v", finished, testCase.wantFinished)
				}
				if finished && got.Text != "found" {
					t.Errorf("Findings = %+v, want the run's result", got)
				}
			})
		})
	}
}
