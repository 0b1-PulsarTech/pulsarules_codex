package vcs

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestRunGit_FailureNamesTheFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "first", map[string]string{"a.txt": "one"})

	_, err := runGit(dir, "show", "HEAD:nonexistent.go")
	if err == nil {
		t.Fatal("runGit: expected an error for a path missing from HEAD")
	}
	if !strings.Contains(err.Error(), "nonexistent.go") {
		t.Fatalf("err = %v, want it to name the missing file", err)
	}
	if isEmptyRepoError(err) {
		t.Fatalf("isEmptyRepoError(%v) = true, want false (repo has a commit)", err)
	}
}

func TestIsEmptyRepoError(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)

	_, emptyRepoErr := runGit(dir, "log", "-1")
	if emptyRepoErr == nil {
		t.Fatal("runGit: expected an error for log on a repo with no commits")
	}

	writeAndCommit(t, dir, "first", map[string]string{"a.txt": "one"})
	_, otherErr := runGit(dir, "show", "HEAD:nonexistent.go")
	if otherErr == nil {
		t.Fatal("runGit: expected an error for a path missing from HEAD")
	}

	testCases := []struct {
		name string
		err  error
		want bool
	}{
		{"empty repo stderr", emptyRepoErr, true},
		{"a different git failure", otherErr, false},
		{"a non-process error", errors.New("boom"), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isEmptyRepoError(testCase.err); got != testCase.want {
				t.Errorf("isEmptyRepoError(%v) = %v, want %v", testCase.err, got, testCase.want)
			}
		})
	}
}

func TestRunGitWithin_Timeout(t *testing.T) {
	t.Parallel()

	_, err := runGitWithin(time.Nanosecond, t.TempDir(), "--version")
	if err == nil {
		t.Fatal("runGitWithin: expected an error for an expired timeout")
	}
	if _, ok := errors.AsType[*process.Error](err); !ok {
		t.Fatalf("err = %T, want *process.Error", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestReads_IgnoreReplaceRefs(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "leaky", map[string]string{"a.txt": "secret\n"})
	writeAndCommit(t, dir, "harmless", map[string]string{"b.txt": "fine\n"})
	secret, err := runGit(dir, "rev-parse", "HEAD~1:a.txt")
	if err != nil {
		t.Fatalf("rev-parse: %v", err)
	}
	fine, err := runGit(dir, "rev-parse", "HEAD:b.txt")
	if err != nil {
		t.Fatalf("rev-parse: %v", err)
	}
	runGitOrFatal(t, dir, "replace", secret, fine)
	runGitOrFatal(t, dir, "replace", "HEAD~1", "HEAD")
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	var seen string
	_, err = repo.StreamBlobs([]string{secret}, 64, func(_ string, content []byte) {
		seen = string(content)
	})
	if err != nil || seen != "secret\n" {
		t.Fatalf("blob = %q, %v, want the original content", seen, err)
	}
	messages, err := repo.RangeMessages("HEAD")
	if err != nil || len(messages) != 2 || messages[0].Text != "leaky" {
		t.Fatalf("messages = %+v, %v, want the original commits", messages, err)
	}
}

func TestRangeMessages_LocalUpstreamIsNotTrusted(t *testing.T) {
	t.Parallel()

	src := t.TempDir()
	initRepo(t, src)
	writeAndCommit(t, src, "published", map[string]string{"a.txt": "a\n"})
	clone := cloneOf(t, src)
	base, err := runGit(clone, "branch", "--show-current")
	if err != nil {
		t.Fatalf("branch: %v", err)
	}
	runGitOrFatal(t, clone, "checkout", "-q", "-b", "feat", "--track", base)
	runGitOrFatal(t, clone, "checkout", "-q", base)
	writeAndCommit(t, clone, "never pushed", map[string]string{"b.txt": "b\n"})
	runGitOrFatal(t, clone, "checkout", "-q", "feat")
	runGitOrFatal(t, clone, "merge", "-q", "--no-ff", "-m", "join", base)
	repo, err := Open(clone)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := repo.RangeMessages(DefaultRange)
	texts := make([]string, 0, len(got))
	for _, msg := range got {
		texts = append(texts, msg.Text)
	}
	slices.Sort(texts)
	if want := []string{"join", "never pushed"}; err != nil || !slices.Equal(texts, want) {
		t.Fatalf("texts = %q (%v), want %q", texts, err, want)
	}
	if note := repo.RangeNote(DefaultRange); !strings.Contains(note, "not a remote") {
		t.Fatalf("note = %q, want the local upstream named", note)
	}
}

func TestRangeMessages_RemoteUpstreamIsUsedAsGiven(t *testing.T) {
	t.Parallel()

	src := t.TempDir()
	initRepo(t, src)
	writeAndCommit(t, src, "published", map[string]string{"a.txt": "a\n"})
	runGitOrFatal(t, src, "checkout", "-q", "-b", "other")
	writeAndCommit(t, src, "on another branch", map[string]string{"o.txt": "o\n"})
	runGitOrFatal(t, src, "checkout", "-q", "-")
	clone := cloneOf(t, src)
	runGitOrFatal(t, clone, "fetch", "-q", "origin", "other:refs/remotes/origin/other")
	runGitOrFatal(t, clone, "merge", "-q", "--ff-only", "origin/other")
	writeAndCommit(t, clone, "local", map[string]string{"b.txt": "b\n"})
	repo, err := Open(clone)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := repo.RangeMessages(DefaultRange)
	texts := make([]string, 0, len(got))
	for _, msg := range got {
		texts = append(texts, msg.Text)
	}
	if want := []string{"on another branch", "local"}; err != nil || !slices.Equal(texts, want) {
		t.Fatalf("texts = %q (%v), want %q", texts, err, want)
	}
	if note := repo.RangeNote(DefaultRange); note != "" {
		t.Fatalf("note = %q, want none for a remote-tracking upstream", note)
	}
}

func TestRunGit_IgnoresInheritedRepositoryVariables(t *testing.T) {
	repo := t.TempDir()
	initRepo(t, repo)
	writeAndCommit(t, repo, "first", map[string]string{"a.txt": "one"})
	other := t.TempDir()
	initRepo(t, other)
	writeAndCommit(t, other, "second", map[string]string{"b.txt": "two"})
	empty := t.TempDir()

	testCases := []struct {
		name string
		env  map[string]string
		args []string
		want string
	}{
		{"git dir", map[string]string{"GIT_DIR": other + "/.git"}, []string{"ls-files"}, "a.txt"},
		{
			"work tree",
			map[string]string{"GIT_WORK_TREE": other},
			[]string{"rev-parse", "--show-toplevel"},
			repo,
		},
		{
			"index file",
			map[string]string{"GIT_INDEX_FILE": empty + "/index"},
			[]string{"ls-files"},
			"a.txt",
		},
		{
			"common dir",
			map[string]string{"GIT_COMMON_DIR": other + "/.git"},
			[]string{"ls-files"},
			"a.txt",
		},
		{
			"object directory",
			map[string]string{"GIT_OBJECT_DIRECTORY": empty},
			[]string{"cat-file", "-t", "HEAD"},
			"commit",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			for name, value := range testCase.env {
				t.Setenv(name, value)
			}
			got, err := RunGit(t.Context(), 0, repo, testCase.args...)
			if err != nil || got != testCase.want {
				t.Fatalf("RunGit = %q, %v; want %q", got, err, testCase.want)
			}
		})
	}
}
