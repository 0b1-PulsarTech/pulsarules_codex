package trust

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func sampleEntries() []projectfile.DelegatedEntry {
	return []projectfile.DelegatedEntry{
		{ID: "lint", Dir: "app", Format: "dart-analyze-json", Run: []string{"dart", "analyze"}},
		{ID: "check", Format: "ruff-check-json", Run: []string{"ruff", "check"}},
	}
}

func TestDigestOf(t *testing.T) {
	t.Parallel()

	base := DigestOf("", sampleEntries())
	testCases := []struct {
		name     string
		edit     func(entries []projectfile.DelegatedEntry) []projectfile.DelegatedEntry
		wantSame bool
	}{
		{
			name: "reordered entries",
			edit: func(entries []projectfile.DelegatedEntry) []projectfile.DelegatedEntry {
				return []projectfile.DelegatedEntry{entries[1], entries[0]}
			},
			wantSame: true,
		},
		{
			name: "an extra argument",
			edit: func(entries []projectfile.DelegatedEntry) []projectfile.DelegatedEntry {
				entries[0].Run = append(entries[0].Run, "--fatal-infos")
				return entries
			},
		},
		{
			name: "a moved argument boundary",
			edit: func(entries []projectfile.DelegatedEntry) []projectfile.DelegatedEntry {
				entries[0].Run = []string{"dart analyze"}
				return entries
			},
		},
		{
			name: "another dir",
			edit: func(entries []projectfile.DelegatedEntry) []projectfile.DelegatedEntry {
				entries[0].Dir = "tools"
				return entries
			},
		},
		{
			name: "a dropped entry",
			edit: func(entries []projectfile.DelegatedEntry) []projectfile.DelegatedEntry {
				return entries[:1]
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := DigestOf("", testCase.edit(sampleEntries()))
			if (got == base) != testCase.wantSame {
				t.Fatalf("digest = %s, base = %s, want same = %v", got, base, testCase.wantSame)
			}
		})
	}
}

func TestIdentify(t *testing.T) {
	t.Parallel()

	plain := t.TempDir()
	repo := t.TempDir()
	vcstest.Git(t, repo, "init", "-q")
	vcstest.Git(t, repo, "commit", "-q", "--allow-empty", "-m", "init")
	linked := filepath.Join(t.TempDir(), "linked")
	vcstest.Git(t, repo, "worktree", "add", "-q", linked, "-b", "probe")
	gitDir := Identity(physical(filepath.Join(repo, ".git")))

	testCases := []struct {
		name string
		root string
		want Identity
	}{
		{name: "a dir outside git", root: plain, want: Identity(physical(plain))},
		{name: "a main checkout", root: repo, want: gitDir},
		{name: "a linked worktree", root: linked, want: gitDir},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Identify(testCase.root); got != testCase.want {
				t.Fatalf("identity = %q, want %q", got, testCase.want)
			}
		})
	}
}
