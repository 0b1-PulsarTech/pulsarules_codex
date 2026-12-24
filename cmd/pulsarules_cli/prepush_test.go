package main

import (
	"os"
	"os/exec"
	"strings"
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

func publish(t *testing.T, dir, branch, file, content string) {
	t.Helper()
	commitOn(t, dir, branch, file, content)
	vcstest.Git(t, dir, "push", "-q", "--no-verify", "origin", branch)
}

func mergeTrunk(t *testing.T, dir, branch string) []string {
	t.Helper()
	vcstest.Git(t, dir, "switch", "-q", branch)
	vcstest.Git(t, dir, "merge", "-q", "--no-ff", "-m", ":volcano: Merge main", "main")
	return []string{"origin", branch}
}

func TestMain_PrePushHookJudgesOnlyWhatTheRemoteLacks(t *testing.T) {
	t.Parallel()

	big := "package acme\n\nconst (\n\tBig = iota\n" + strings.Repeat("\t_\n", 40) + ")\n"
	published := func(t *testing.T, dir, file, content string) {
		t.Helper()
		publish(t, dir, "feat/a", "extra.go", cleanSource)
		publish(t, dir, "main", file, content)
	}
	ownEmailOnly := func(t *testing.T, dir string) {
		t.Helper()
		email := vcstest.Git(t, dir, "log", "-1", "--format=%ae")
		writeRepoFile(t, dir, ".git/pulsarules.yaml", "version: 1\nanalyzers:\n"+
			"  commit-author:\n    params:\n      expected_email: "+email+"\n")
	}
	commitAsPeer := func(t *testing.T, dir, branch string) {
		t.Helper()
		vcstest.Git(t, dir, "switch", "-q", branch)
		writeRepoFile(t, dir, "peer.go", cleanSource)
		vcstest.Git(t, dir, "add", "peer.go")
		peer := []string{"GIT_AUTHOR_EMAIL=peer@example.test"}
		message := ":herb: feat(acme): Add peer"
		if out, err := vcstest.TryWithEnv(t, dir, peer, "commit", "-qm", message); err != nil {
			t.Fatalf("commit: %v: %s", err, out)
		}
	}
	runPushCases(t, []pushCase{
		{
			name: "a new commit over the size cap on a published branch is still blocked",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				published(t, dir, "peer.go", cleanSource)
				commitOn(t, dir, "feat/a", "big.go", big)
				return []string{"origin", "feat/a"}
			},
			wantBlock: "commit-size",
		},
		{
			name: "a new commit by someone else is still blocked",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				ownEmailOnly(t, dir)
				publish(t, dir, "feat/a", "extra.go", cleanSource)
				commitAsPeer(t, dir, "feat/a")
				return []string{"origin", "feat/a"}
			},
			wantBlock: "commit-author",
		},
		{
			name: "a merge of the trunk into a published branch",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				published(t, dir, "big.go", big)
				return mergeTrunk(t, dir, "feat/a")
			},
		},
		{
			name: "a published branch rebased on the trunk",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				published(t, dir, "big.go", big)
				vcstest.Git(t, dir, "switch", "-q", "feat/a")
				vcstest.Git(t, dir, "rebase", "-q", "main")
				return []string{"--force-with-lease", "origin", "feat/a"}
			},
		},
		{
			name: "a merge of a trunk that carries a violation",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				published(t, dir, "acme.go", violationSource)
				return mergeTrunk(t, dir, "feat/a")
			},
		},
		{
			name: "a branch stacked on a published one",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				publish(t, dir, "feat/a", "big.go", big)
				commitOn(t, dir, "feat/b", "extra.go", cleanSource)
				return []string{"origin", "feat/b"}
			},
		},
		{
			name: "a trunk commit by someone else under an expected email",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				ownEmailOnly(t, dir)
				publish(t, dir, "feat/a", "extra.go", cleanSource)
				commitAsPeer(t, dir, "main")
				vcstest.Git(t, dir, "push", "-q", "--no-verify", "origin", "main")
				return mergeTrunk(t, dir, "feat/a")
			},
		},
		{
			name: "a new ref pushed to the url of a remote",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				publish(t, dir, "main", "big.go", big)
				commitOn(t, dir, "feat/a", "extra.go", cleanSource)
				return []string{vcstest.Git(t, dir, "remote", "get-url", "origin"), "feat/a"}
			},
		},
	})
}

func TestMain_PrePushHookLintsTheCheckout(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skip("golangci-lint is not installed")
	}
	const (
		broken    = "package acme\n\nfunc Broken() int { return missing }\n"
		unchecked = "package acme\n\nimport \"os\"\n\nfunc Drop() { os.Remove(\"acme.tmp\") }\n"
		strict    = "version: \"2\"\nseverity:\n  default: error\n" +
			"linters:\n  default: none\n  enable: [errcheck]\n"
	)
	runPushCases(t, []pushCase{
		{
			name: "a commit that does not compile beside an untracked file",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/bad", "broken.go", broken)
				writeRepoFile(t, dir, "note.txt", "note\n")
				return []string{"origin", "feat/bad"}
			},
			wantBlock: "golangci-lint/typecheck",
		},
		{
			name: "a lint error on a branch that is not checked out",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				publish(t, dir, "main", ".golangci.yml", strict)
				commitOn(t, dir, "feat/bad", "drop.go", unchecked)
				vcstest.Git(t, dir, "switch", "-q", "main")
				return []string{"origin", "feat/bad"}
			},
			wantBlock: "golangci-lint/errcheck",
		},
		{
			name: "a lint error under an untracked linter config",
			prepare: func(t *testing.T, dir string) []string {
				t.Helper()
				commitOn(t, dir, "feat/bad", "drop.go", unchecked)
				writeRepoFile(t, dir, ".golangci.yml", strict)
				return []string{"origin", "feat/bad"}
			},
			wantBlock: "golangci-lint/errcheck",
		},
	})
}
