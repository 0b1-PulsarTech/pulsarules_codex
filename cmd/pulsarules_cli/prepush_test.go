package main

import (
	"os"
	"os/exec"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func addRemote(t *testing.T, dir, name string) {
	t.Helper()
	bare := t.TempDir()
	vcstest.Git(t, bare, "init", "-q", "--bare", "-b", "main")
	vcstest.Git(t, dir, "remote", "add", name, bare)
}

func commitOn(t *testing.T, dir, branch, file, content string) {
	t.Helper()
	if _, err := vcstest.Try(t, dir, "switch", "-q", branch); err != nil {
		vcstest.Git(t, dir, "switch", "-q", "-c", branch)
	}
	writeRepoFile(t, dir, file, content)
	vcstest.Git(t, dir, "add", file)
	vcstest.Git(t, dir, "commit", "-q", "-m", ":seedling: feat(acme): Change")
}

type pushCase struct {
	name      string
	prepare   func(t *testing.T, dir string) []string
	wantBlock string
}

const extraViolation = "package acme\n\nimport _ \"net/http\"\n\nconst Extra = 1\n"

func commitViolation(t *testing.T, dir string) []string {
	t.Helper()
	commitOn(t, dir, "feat/bad", "acme.go", violationSource)
	return []string{"origin", "feat/bad"}
}

func writeBaseline(t *testing.T, dir string) {
	t.Helper()
	cli := exec.CommandContext(t.Context(), os.Args[0],
		"governance", "--project", dir, "--all-files", "--baseline", "write", "--apply")
	cli.Env = append(os.Environ(), runAsCLIVariable+"=1", "XDG_CONFIG_HOME="+t.TempDir())
	if out, err := cli.CombinedOutput(); err != nil {
		t.Fatalf("write baseline: %v: %s", err, out)
	}
}

func runPushCases(t *testing.T, testCases []pushCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newHookRepo(t, "pre-push")
			addRemote(t, repo.dir, "origin")
			vcstest.Git(t, repo.dir, "push", "-q", "--no-verify", "origin", "main")
			args := append([]string{"push", "-q"}, testCase.prepare(t, repo.dir)...)

			out, err := vcstest.TryWithEnv(t, repo.dir, repo.env, args...)
			assertBlock(t, out, err, testCase.wantBlock)
		})
	}
}

func TestMain_PrePushHookBlocksWhatIsPushed(t *testing.T) {
	t.Parallel()

	runPushCases(t, []pushCase{
		{
			name:      "violating commit and a clean worktree",
			prepare:   commitViolation,
			wantBlock: "forbidden-import",
		},
		{
			name: "violating commit added to a published branch",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/bad", "acme.go", changedSource)
				vcstest.Git(t, dir, "push", "-q", "--no-verify", "origin", "feat/bad")
				commitOn(t, dir, "feat/bad", "acme.go", violationSource)
				return []string{"origin", "feat/bad"}
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "violating commit fixed only in the worktree",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				refs := commitViolation(t, dir)
				writeRepoFile(t, dir, "acme.go", cleanSource)
				return refs
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "violation below a clean tip of a new branch",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/bad", "extra.go", extraViolation)
				commitOn(t, dir, "feat/bad", "acme.go", changedSource)
				return []string{"origin", "feat/bad"}
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "violating branch that is not checked out",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				refs := commitViolation(t, dir)
				vcstest.Git(t, dir, "switch", "-q", "main")
				return refs
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "one violating branch among two",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/good", "acme.go", changedSource)
				vcstest.Git(t, dir, "switch", "-q", "main")
				commitOn(t, dir, "feat/bad", "acme.go", violationSource)
				vcstest.Git(t, dir, "switch", "-q", "feat/good")
				return []string{"origin", "feat/good", "feat/bad"}
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "annotated tag on a violating commit",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitViolation(t, dir)
				vcstest.Git(t, dir, "tag", "-a", "-m", "v1", "v1")
				return []string{"origin", "v1"}
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "first push to an empty remote",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "main", "acme.go", violationSource)
				addRemote(t, dir, "empty")
				return []string{"empty", "main"}
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "untyped name of a branch that is not checked out",
			prepare: func(*testing.T, string) []string {
				return []string{"origin", "main:refs/heads/untyped"}
			},
			wantBlock: "branch-name",
		},
	})
}

func TestMain_PrePushHookLetsTheRestThrough(t *testing.T) {
	t.Parallel()

	runPushCases(t, []pushCase{
		{
			name: "violation only in the worktree",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/good", "acme.go", changedSource)
				writeRepoFile(t, dir, "acme.go", violationSource)
				return []string{"origin", "feat/good"}
			},
		},
		{
			name: "violation only in an untracked file",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/good", "acme.go", changedSource)
				writeRepoFile(t, dir, "extra.go", extraViolation)
				return []string{"origin", "feat/good"}
			},
		},
		{
			name: "violation the remote already has",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/old", "acme.go", violationSource)
				vcstest.Git(t, dir, "push", "-q", "--no-verify", "origin", "feat/old")
				commitOn(t, dir, "feat/old", "extra.go", cleanSource)
				return []string{"origin", "feat/old"}
			},
		},
		{
			name: "violation an uncommitted baseline records",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				refs := commitViolation(t, dir)
				writeBaseline(t, dir)
				return refs
			},
		},
		{
			name: "delete of a remote branch",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				vcstest.Git(t, dir, "push", "-q", "--no-verify", "origin", "main:feat/gone")
				writeRepoFile(t, dir, "acme.go", violationSource)
				return []string{"origin", ":feat/gone"}
			},
		},
	})
}
