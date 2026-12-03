package marker

import (
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestRemind(t *testing.T) {
	t.Parallel()

	const span = 5 * time.Minute
	const calls = 3
	testCases := []struct {
		name     string
		counters []int64
		want     []Verdict
	}{
		{"first claim blocks", []int64{0}, []Verdict{VerdictBlock}},
		{"repeat is quiet", []int64{0, 2}, []Verdict{VerdictBlock, VerdictQuiet}},
		{
			"repeat after the calls reminds",
			[]int64{0, 3},
			[]Verdict{VerdictBlock, VerdictRemind},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "marker")
			var got []Verdict
			for _, counter := range testCase.counters {
				got = append(got, Remind(path, path+".lock", span, calls, counter))
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("verdicts = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestRemindTriggers(t *testing.T) {
	t.Parallel()

	const span = 5 * time.Minute
	testCases := []struct {
		name    string
		counter int64
		age     time.Duration
		want    Verdict
	}{
		{"fresh and few calls", 2, time.Minute, VerdictQuiet},
		{"calls reached", 3, time.Minute, VerdictRemind},
		{"age reached", 1, span, VerdictRemind},
		{"age past", 0, time.Hour, VerdictRemind},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "marker")
			Remind(path, path+".lock", span, 3, 0)
			aged := time.Now().Add(-testCase.age)
			if err := os.Chtimes(path, aged, aged); err != nil {
				t.Fatal(err)
			}
			got := Remind(path, path+".lock", span, 3, testCase.counter)
			if got != testCase.want {
				t.Errorf("verdict = %v, want %v", got, testCase.want)
			}
			if testCase.want == VerdictRemind {
				again := Remind(path, path+".lock", span, 3, testCase.counter)
				if again != VerdictQuiet {
					t.Errorf("claim after a reminder = %v, want quiet", again)
				}
			}
		})
	}
}

func TestRemindLockUnusable(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "marker")
	lock := filepath.Join(t.TempDir(), "missing", "lock")
	if got := Remind(path, lock, time.Minute, 3, 0); got != VerdictBlock {
		t.Errorf("verdict with an unusable lock = %v, want block", got)
	}
}

func TestBumpConcurrent(t *testing.T) {
	t.Parallel()

	const workers = 40
	path := filepath.Join(t.TempDir(), "calls")
	start := make(chan struct{})
	var group sync.WaitGroup
	for range workers {
		group.Go(func() {
			<-start
			Bump(path)
		})
	}
	close(start)
	group.Wait()
	if got := Count(path); got != workers {
		t.Errorf("count after %d concurrent bumps = %d", workers, got)
	}
}

func TestBump(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "calls")
	if got := Count(path); got != 0 {
		t.Fatalf("count before any bump = %d, want 0", got)
	}
	for want := int64(1); want <= 3; want++ {
		if got := Bump(path); got != want {
			t.Errorf("bump = %d, want %d", got, want)
		}
	}
	if got := Count(path); got != 3 {
		t.Errorf("count = %d, want 3", got)
	}
}
