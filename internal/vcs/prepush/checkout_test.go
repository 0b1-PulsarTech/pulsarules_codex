package prepush

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type seen struct {
	isHome bool
	branch string
	files  string
}

func observe(t *testing.T, home string, pushed Pushed) seen {
	t.Helper()
	branch, err := pushed.CurrentBranch()
	if err != nil {
		t.Errorf("CurrentBranch: %v", err)
	}
	entries, err := filepath.Glob(filepath.Join(pushed.Root(), "*.txt"))
	if err != nil {
		t.Errorf("list: %v", err)
	}
	names := make([]string, len(entries))
	for idx, entry := range entries {
		names[idx] = filepath.Base(entry)
	}
	return seen{isHome: pushed.Root() == home, branch: branch, files: strings.Join(names, " ")}
}

func TestEach(t *testing.T) {
	t.Parallel()

	const whole = "base.txt one.txt two.txt"
	testCases := []struct {
		name    string
		prepare func(t *testing.T, repo fixture) string
		want    seen
	}{
		{
			name: "a clean worktree at the tip is judged in place",
			prepare: func(_ *testing.T, repo fixture) string {
				return repo.tip
			},
			want: seen{isHome: true, branch: "feat/acme", files: whole},
		},
		{
			name: "an untracked file moves the judging to a checkout",
			prepare: func(t *testing.T, repo fixture) string {
				t.Helper()
				stray := filepath.Join(repo.repo.Root(), "stray.txt")
				if err := os.WriteFile(stray, nil, 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
				return repo.tip
			},
			want: seen{branch: "feat/acme", files: whole},
		},
		{
			name: "a commit that is not checked out is judged in a checkout",
			prepare: func(_ *testing.T, repo fixture) string {
				return repo.middle
			},
			want: seen{branch: "feat/acme", files: "base.txt one.txt"},
		},
		{
			name: "the checkout runs no post-checkout hook",
			prepare: func(t *testing.T, repo fixture) string {
				t.Helper()
				hook := filepath.Join(repo.repo.Root(), ".git", "hooks", "post-checkout")
				const script = "#!/bin/sh\ntouch hook-ran.txt\n"
				//nolint:gosec // G306: a git hook must be executable.
				if err := os.WriteFile(hook, []byte(script), 0o700); err != nil {
					t.Fatalf("write hook: %v", err)
				}
				return repo.middle
			},
			want: seen{branch: "feat/acme", files: "base.txt one.txt"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			home := repo.repo.Root()
			tip := testCase.prepare(t, repo)
			refs := "HEAD " + tip + " refs/heads/feat/acme " + repo.zero + "\n"

			var got seen
			var scratch string
			err := Each(repo.repo, "origin", strings.NewReader(refs), func(pushed Pushed) error {
				got, scratch = observe(t, home, pushed), pushed.Root()
				return nil
			})
			if err != nil {
				t.Fatalf("Each: %v", err)
			}
			if got != testCase.want {
				t.Fatalf("judged %+v, want %+v", got, testCase.want)
			}
			if _, statErr := os.Stat(scratch); !got.isHome && !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("checkout %s survived: %v", scratch, statErr)
			}
			listed := vcstest.Git(t, home, "worktree", "list", "--porcelain")
			if count := strings.Count(listed, "worktree "); count != 1 {
				t.Fatalf("worktrees = %d, want only the repository's own:\n%s", count, listed)
			}
		})
	}
}

func TestEach_Failures(t *testing.T) {
	t.Parallel()

	errRefused := errors.New("refused")
	testCases := []struct {
		name      string
		refs      func(repo fixture) string
		wantErr   error
		wantCalls int
	}{
		{
			name: "every ref is judged after one is refused",
			refs: func(repo fixture) string {
				return "a " + repo.middle + " refs/heads/feat/one " + repo.zero + "\n" +
					"b " + repo.tip + " refs/heads/feat/two " + repo.zero + "\n"
			},
			wantErr: errRefused, wantCalls: 2,
		},
		{
			name:    "a malformed line judges nothing",
			refs:    func(fixture) string { return "nonsense\n" },
			wantErr: ErrMalformedRef,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newFixture(t)
			refs := strings.NewReader(testCase.refs(repo))
			calls := 0
			err := Each(repo.repo, "origin", refs, func(Pushed) error {
				calls++
				return errRefused
			})
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Each() err = %v, want %v", err, testCase.wantErr)
			}
			if calls != testCase.wantCalls {
				t.Fatalf("judge ran %d time(s), want %d", calls, testCase.wantCalls)
			}
		})
	}
}
