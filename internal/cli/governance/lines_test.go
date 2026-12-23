package governance

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func branchCheckout(t *testing.T, trunk string) *vcs.Repository {
	t.Helper()

	dir := t.TempDir()
	write := func(name string) {
		if err := os.WriteFile(
			filepath.Join(dir, name),
			[]byte("package acme\n"),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(message string) {
		vcstest.Git(t, dir, "add", "-A")
		vcstest.Git(
			t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.test",
			"commit", "-q", "-m", message,
		)
	}
	vcstest.Git(t, dir, "init", "-q", "-b", trunk)
	write("base.go")
	commit("base")
	vcstest.Git(t, dir, "checkout", "-q", "-b", "feat/acme")
	write("committed.go")
	commit("branch")
	write("dirty.go")
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestCommand_withChanges(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		trunk string
		req   governance.Request
		want  []string
	}{
		{
			name: "changed reads the branch commits and the worktree", trunk: "main",
			req:  governance.Request{Scope: governance.ScopeChanged},
			want: []string{"committed.go", "dirty.go"},
		},
		{
			name: "without a trunk the session reads the worktree itself", trunk: "work",
			req: governance.Request{Scope: governance.ScopeChanged},
		},
		{
			name: "full keeps its own file set", trunk: "main",
			req: governance.Request{Scope: governance.ScopeFull},
		},
		{
			name: "every file needs no change list", trunk: "main",
			req: governance.Request{Scope: governance.ScopeChanged, Files: governance.FileSetAll},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cmd := Command{changedLines: true}
			req, err := cmd.withChanges(testCase.req, branchCheckout(t, testCase.trunk))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			if req.Status != nil {
				for _, change := range req.Status.Changes {
					got = append(got, change.Path)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("changed files = %v, want %v", got, testCase.want)
			}
			_, hasCommitted := (*req.Lines)["committed.go"]
			if hasCommitted != (len(testCase.want) > 0) {
				t.Errorf("lines = %v, want the branch commit only with a base", *req.Lines)
			}
		})
	}
}
