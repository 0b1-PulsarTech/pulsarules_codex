package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/selfbin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/githook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

const runAsCLIVariable = "PULSARULES_TEST_RUN_AS_CLI"

func TestMain(m *testing.M) {
	if os.Getenv(runAsCLIVariable) == "1" {
		main()
		os.Exit(0)
	}
	vcstest.Scrub()
	os.Exit(m.Run())
}

const (
	cleanSource     = "package acme\n"
	violationSource = "package acme\n\nimport _ \"net/http\"\n"
)

type hookRepo struct {
	dir string
	env []string
}

func writeRepoFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func newHookRepo(t *testing.T, hook string) hookRepo {
	t.Helper()
	dir := t.TempDir()
	vcstest.Init(t, dir)
	const config = `version: 1
analyzers:
  forbidden-import:
    severity: error
    params:
      imports: [net/http]
  commit-size:
    params:
      max_added: 30
`
	writeRepoFile(t, dir, ".pulsarules.yaml", config)
	writeRepoFile(t, dir, "go.mod", "module example.test/acme\n\ngo 1.27\n")
	writeRepoFile(t, dir, "acme.go", cleanSource)
	vcstest.Git(t, dir, "add", ".")
	vcstest.Git(t, dir, "commit", "-q", "-m", ":ghost: Initial Commit")
	if _, err := githook.Install(dir, []string{hook}, githook.Options{}); err != nil {
		t.Fatalf("install %s: %v", hook, err)
	}
	binary := filepath.Join(dir, ".git", "hooks", selfbin.Name)
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test binary: %v", err)
	}
	if err = os.Symlink(self, binary); err != nil {
		t.Fatalf("link test binary: %v", err)
	}
	env := []string{runAsCLIVariable + "=1", "XDG_CONFIG_HOME=" + t.TempDir()}
	return hookRepo{dir: dir, env: env}
}

func (repo hookRepo) commit(
	t *testing.T,
	dir string,
	env []string,
	args ...string,
) (string, error) {
	t.Helper()
	full := append([]string{"commit", "-q", "-m", ":seedling: feat(acme): Change"}, args...)
	return vcstest.TryWithEnv(t, dir, slices.Concat(repo.env, env), full...)
}

type commitInput struct{ env, args []string }

func TestMain_PreCommitHookJudgesWhatIsCommitted(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		prepare     func(t *testing.T, dir string) commitInput
		wantBlocked bool
	}{
		{
			name: "staged violation",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", violationSource)
				vcstest.Git(t, dir, "add", "acme.go")
				return commitInput{}
			},
			wantBlocked: true,
		},
		{
			name: "commit all",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", violationSource)
				return commitInput{args: []string{"-a"}}
			},
			wantBlocked: true,
		},
		{
			name: "commit of a named path",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", violationSource)
				return commitInput{args: []string{"--", "acme.go"}}
			},
			wantBlocked: true,
		},
		{
			name: "violation only in the index",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", violationSource)
				vcstest.Git(t, dir, "add", "acme.go")
				writeRepoFile(t, dir, "acme.go", cleanSource)
				return commitInput{}
			},
			wantBlocked: true,
		},
		{
			name: "new file in the index and deleted from disk",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "extra.go", violationSource)
				vcstest.Git(t, dir, "add", "extra.go")
				if err := os.Remove(filepath.Join(dir, "extra.go")); err != nil {
					t.Fatalf("remove extra.go: %v", err)
				}
				return commitInput{}
			},
			wantBlocked: true,
		},
		{
			name: "violation only in a caller supplied index",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				env := []string{"GIT_INDEX_FILE=" + filepath.Join(t.TempDir(), "index")}
				vcstest.GitWithEnv(t, dir, env, "read-tree", "HEAD")
				writeRepoFile(t, dir, "acme.go", violationSource)
				vcstest.GitWithEnv(t, dir, env, "add", "acme.go")
				writeRepoFile(t, dir, "acme.go", cleanSource)
				return commitInput{env: env}
			},
			wantBlocked: true,
		},
		{
			name: "violation only in the worktree",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", "package acme\n\nconst Name = 1\n")
				vcstest.Git(t, dir, "add", "acme.go")
				writeRepoFile(t, dir, "acme.go", violationSource)
				return commitInput{}
			},
		},
		{
			name: "clean commit all",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", "package acme\n\nconst Name = 1\n")
				return commitInput{args: []string{"-a"}}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newHookRepo(t, "pre-commit")
			input := testCase.prepare(t, repo.dir)
			out, err := repo.commit(t, repo.dir, input.env, input.args...)
			isBlocked := err != nil && strings.Contains(err.Error(), "forbidden-import")
			if isBlocked != testCase.wantBlocked || (err != nil) != testCase.wantBlocked {
				t.Fatalf("blocked = %v, want %v: %s%v", isBlocked, testCase.wantBlocked, out, err)
			}
		})
	}
}

func TestMain_HooksInALinkedWorktreeReadItsIndex(t *testing.T) {
	t.Parallel()

	repo := newHookRepo(t, "pre-commit")
	linked := filepath.Join(t.TempDir(), "linked")
	vcstest.Git(t, repo.dir, "worktree", "add", "-q", "-b", "feat/linked", linked)
	writeRepoFile(t, linked, "acme.go", violationSource)

	out, err := repo.commit(t, linked, nil, "-a")
	if err == nil || !strings.Contains(err.Error(), "forbidden-import") {
		t.Fatalf("commit = %q, %v; want a forbidden-import block", out, err)
	}
}

func TestMain_CommitMsgHookReadsTheCommitIndex(t *testing.T) {
	t.Parallel()

	repo := newHookRepo(t, "commit-msg")
	writeRepoFile(t, repo.dir, "acme.go", cleanSource+strings.Repeat("\nconst _ = 1\n", 40))

	out, err := repo.commit(t, repo.dir, nil, "-a")
	if err == nil || !strings.Contains(err.Error(), "commit-size") {
		t.Fatalf("commit = %q, %v; want a commit-size block", out, err)
	}
}
