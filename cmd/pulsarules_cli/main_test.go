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
	changedSource   = "package acme\n\nconst Name = 1\n"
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

func assertBlock(t *testing.T, out string, err error, want string) {
	t.Helper()
	if want == "" && err != nil {
		t.Fatalf("commit was blocked: %s%v", out, err)
	}
	if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Fatalf("commit = %q, %v; want a block naming %s", out, err, want)
	}
}

func TestMain_PreCommitHookJudgesWhatIsCommitted(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		prepare   func(t *testing.T, dir string) commitInput
		wantBlock string
	}{
		{
			name: "staged violation",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", violationSource)
				vcstest.Git(t, dir, "add", "acme.go")
				return commitInput{}
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "commit all",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", violationSource)
				return commitInput{args: []string{"-a"}}
			},
			wantBlock: "forbidden-import",
		},
		{
			name: "commit of a named path",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", violationSource)
				return commitInput{args: []string{"--", "acme.go"}}
			},
			wantBlock: "forbidden-import",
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
			wantBlock: "forbidden-import",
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
			wantBlock: "forbidden-import",
		},
		{
			name: "index the caller placed outside the git dir",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				env := []string{"GIT_INDEX_FILE=" + filepath.Join(t.TempDir(), "index")}
				vcstest.GitWithEnv(t, dir, env, "read-tree", "HEAD")
				writeRepoFile(t, dir, "acme.go", violationSource)
				vcstest.GitWithEnv(t, dir, env, "add", "acme.go")
				writeRepoFile(t, dir, "acme.go", cleanSource)
				return commitInput{env: env}
			},
			wantBlock: "unset GIT_INDEX_FILE",
		},
		{
			name: "violation only in the worktree",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", changedSource)
				vcstest.Git(t, dir, "add", "acme.go")
				writeRepoFile(t, dir, "acme.go", violationSource)
				return commitInput{}
			},
		},
		{
			name: "clean commit all",
			prepare: func(t *testing.T, dir string) commitInput {
				t.Helper()
				writeRepoFile(t, dir, "acme.go", changedSource)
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
			assertBlock(t, out, err, testCase.wantBlock)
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

func addLinkedCheckout(t *testing.T, parent string) string {
	t.Helper()
	linked := filepath.Join(t.TempDir(), "linked")
	vcstest.Git(t, parent, "worktree", "add", "-q", "-b", "feat/linked", linked)
	return linked
}

func addSubmodule(t *testing.T, parent string) string {
	t.Helper()
	source := newHookRepo(t, "pre-commit").dir
	vcstest.Git(t, parent, "-c", "protocol.file.allow=always", "submodule", "add", "-q",
		source, "sub")
	return filepath.Join(parent, "sub")
}

func replaceHook(t *testing.T, dir, script string) {
	t.Helper()
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if err := os.Remove(hook); err != nil {
		t.Fatalf("remove hook: %v", err)
	}
	//nolint:gosec // G306: git only runs an executable hook.
	if err := os.WriteFile(hook, []byte(script), 0o700); err != nil {
		t.Fatalf("write hook: %v", err)
	}
}

func TestMain_ParentHookJudgesAnotherCheckoutByItsOwnIndex(t *testing.T) {
	t.Parallel()

	const script = "#!/bin/sh\nexec .git/hooks/" + selfbin.Name +
		" governance --project \"$TARGET\" --scope commit\n"
	testCases := []struct {
		name      string
		checkout  func(t *testing.T, parent string) string
		source    string
		wantBlock string
	}{
		{name: "clean linked worktree", checkout: addLinkedCheckout, source: changedSource},
		{name: "clean submodule", checkout: addSubmodule, source: changedSource},
		{
			name: "linked worktree with a violation", checkout: addLinkedCheckout,
			source: violationSource, wantBlock: "forbidden-import",
		},
		{
			name: "submodule with a violation", checkout: addSubmodule,
			source: violationSource, wantBlock: "forbidden-import",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := newHookRepo(t, "pre-commit")
			target := testCase.checkout(t, repo.dir)
			writeRepoFile(t, target, "acme.go", testCase.source)
			vcstest.Git(t, target, "add", "acme.go")
			replaceHook(t, repo.dir, script)
			writeRepoFile(t, repo.dir, "note.txt", "note\n")
			vcstest.Git(t, repo.dir, "add", "note.txt")

			out, err := repo.commit(t, repo.dir, []string{"TARGET=" + target})
			assertBlock(t, out, err, testCase.wantBlock)
		})
	}
}
