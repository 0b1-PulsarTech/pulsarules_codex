package vcs

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRangeChanges(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	body := "package a\n\nfunc keep() {}\nfunc more() {}\nfunc extra() {}\nfunc tail() {}\n"
	writeAndCommit(t, dir, "base", map[string]string{
		"kept.go": "kept\n", "moved.go": body, "gone.go": "gone\n", "other.go": "other\n",
	})
	vcstest.Git(t, dir, "tag", "base")
	vcstest.Git(t, dir, "mv", "moved.go", "renamed.go")
	vcstest.Git(t, dir, "rm", "-q", "gone.go")
	writeAndCommit(t, dir, "edit", map[string]string{"kept.go": "kept\nmore\n", "fresh.go": "x\n"})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	testCases := []struct {
		name    string
		rng     string
		want    []string
		wantErr bool
	}{
		{
			"edits, additions and renames, no deletions", "base..HEAD",
			[]string{"fresh.go", "kept.go", "renamed.go"},
			false,
		},
		{"empty range", "HEAD..HEAD", nil, false},
		{"blank range", "", nil, true},
		{"single revision is not a range", "HEAD", nil, true},
		{"unknown ref", "nope..HEAD", nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			changes, rangeErr := repo.RangeChanges(testCase.rng)
			if (rangeErr != nil) != testCase.wantErr {
				t.Fatalf(
					"RangeChanges(%q) err = %v, wantErr %v",
					testCase.rng,
					rangeErr,
					testCase.wantErr,
				)
			}
			var got []string
			for _, change := range changes {
				got = append(got, change.Path)
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("RangeChanges(%q) = %v, want %v", testCase.rng, got, testCase.want)
			}
		})
	}
}
