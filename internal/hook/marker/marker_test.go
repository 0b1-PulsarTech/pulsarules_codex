package marker

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestClaim(t *testing.T) {
	t.Parallel()

	const span = 30 * time.Minute
	testCases := []struct {
		name  string
		waits []time.Duration
		want  []bool
	}{
		{"first claim wins", nil, []bool{true}},
		{"inside the window is muted", []time.Duration{time.Minute}, []bool{true, false}},
		{"at the window edge reopens", []time.Duration{span}, []bool{true, true}},
		{
			"a muted call does not extend the window",
			[]time.Duration{20 * time.Minute, 11 * time.Minute},
			[]bool{true, false, true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "marker")
				got := []bool{Claim(path, path+".lock", span)}
				for _, wait := range testCase.waits {
					time.Sleep(wait)
					got = append(got, Claim(path, path+".lock", span))
				}
				if len(got) != len(testCase.want) {
					t.Fatalf("claims = %v, want %v", got, testCase.want)
				}
				for at := range got {
					if got[at] != testCase.want[at] {
						t.Errorf("claims = %v, want %v", got, testCase.want)
					}
				}
			})
		})
	}
}

func TestClaim_RaceHasOneWinner(t *testing.T) {
	t.Parallel()

	const workers, rounds = 10, 100
	testCases := []struct {
		name  string
		stamp string
	}{
		{"no marker", ""},
		{"stale marker", "1"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			for round := range rounds {
				path := filepath.Join(t.TempDir(), "marker")
				if testCase.stamp != "" {
					if err := os.WriteFile(path, []byte(testCase.stamp), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				start := make(chan struct{})
				results := make(chan bool, workers)
				var group sync.WaitGroup
				for range workers {
					group.Go(func() {
						<-start
						results <- Claim(path, path+".lock", time.Hour)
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
					t.Fatalf("round %d: winners = %d, want 1", round, winners)
				}
			}
		})
	}
}

func TestClaim_Lock(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		lockAge  *time.Duration
		missing  bool
		wantWin  bool
		wantLock bool
	}{
		{"no lock", nil, false, true, false},
		{"fresh lock held by a racer", new(time.Second), false, false, true},
		{"expired lock from a crash", new(2 * time.Minute), false, true, false},
		{"lock cannot be created", nil, true, true, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := filepath.Join(dir, "marker")
			lock := filepath.Join(dir, "marker.lock")
			if testCase.missing {
				lock = filepath.Join(dir, "missing", "marker.lock")
			}
			if testCase.lockAge != nil {
				if err := os.WriteFile(lock, nil, 0o600); err != nil {
					t.Fatal(err)
				}
				past := time.Now().Add(-*testCase.lockAge)
				if err := os.Chtimes(lock, past, past); err != nil {
					t.Fatal(err)
				}
			}
			if got := Claim(path, lock, time.Hour); got != testCase.wantWin {
				t.Errorf("Claim = %v, want %v", got, testCase.wantWin)
			}
			_, err := os.Stat(lock)
			if held := err == nil; held != testCase.wantLock {
				t.Errorf("lock present = %v, want %v", held, testCase.wantLock)
			}
		})
	}
}

func TestFresh(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content *string
		want    bool
	}{
		{"missing marker", nil, false},
		{"unreadable stamp", new("not a number"), false},
		{"stamp in the future", new("9223372036854775807"), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "marker")
			if testCase.content != nil {
				if err := os.WriteFile(path, []byte(*testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := Fresh(path, time.Hour); got != testCase.want {
				t.Errorf("Fresh = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFresh_AfterClaim(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "marker")
		Claim(path, path+".lock", time.Hour)
		if !Fresh(path, time.Hour) {
			t.Error("Fresh = false right after a claim")
		}
		time.Sleep(time.Hour)
		if Fresh(path, time.Hour) {
			t.Error("Fresh = true after the window")
		}
	})
}

func TestOnce(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "marker")
	if !Once(path) {
		t.Fatal("first Once lost")
	}
	if Once(path) {
		t.Error("second Once won")
	}
}

func TestOnce_UnwritableDirStaysOpen(t *testing.T) {
	t.Parallel()

	if !Once(filepath.Join(t.TempDir(), "missing", "marker")) {
		t.Error("Once = false when the marker cannot be written")
	}
}
