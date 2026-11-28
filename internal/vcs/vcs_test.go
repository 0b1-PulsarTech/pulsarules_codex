package vcs

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func commitEnv(authorDate string) []string {
	if authorDate == "" {
		authorDate = "2024-01-01T00:00:00Z"
	}
	return append(
		os.Environ(),
		"GIT_AUTHOR_DATE="+authorDate,
		"GIT_COMMITTER_DATE="+authorDate,
	)
}

func runGitOrFatal(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(
		context.Background(), "git", append([]string{"-C", dir}, args...)...,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	runGitOrFatal(t, dir, "init", "-q")
	runGitOrFatal(t, dir, "config", "user.email", "test@example.com")
	runGitOrFatal(t, dir, "config", "user.name", "Test")
}

func writeAndCommit(t *testing.T, dir, msg string, files map[string]string) {
	t.Helper()
	for path, content := range files {
		writeFile(t, dir, path, content)
	}
	runGitOrFatal(t, dir, "add", "-A")

	cmd := exec.CommandContext(context.Background(), "git", "-C", dir, "commit", "-q", "-m", msg)
	cmd.Env = commitEnv("")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
}

func TestOpen_NotARepository(t *testing.T) {
	t.Parallel()

	_, err := Open(t.TempDir())
	if !errors.Is(err, ErrNoRepository) {
		t.Fatalf("Open() err = %v, want ErrNoRepository", err)
	}
}

func TestOpen_EmptyRepository(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	subjects, err := repo.RecentSubjects(10)
	if err != nil {
		t.Fatalf("RecentSubjects: %v", err)
	}
	if subjects != nil {
		t.Fatalf("RecentSubjects() = %v, want nil", subjects)
	}

	epoch, ok, err := repo.HeadAuthorEpoch()
	if err != nil {
		t.Fatalf("HeadAuthorEpoch: %v", err)
	}
	if ok || epoch != 0 {
		t.Fatalf("HeadAuthorEpoch() = (%d, %v), want (0, false)", epoch, ok)
	}
}

func TestRoot(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	wantRoot, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", dir, err)
	}
	gotRoot, err := filepath.EvalSymlinks(repo.Root())
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", repo.Root(), err)
	}
	if gotRoot != wantRoot {
		t.Fatalf("Root() = %q, want %q", gotRoot, wantRoot)
	}
}

func TestHeadAuthorEpoch(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "first", map[string]string{"a.txt": "one"})

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	epoch, ok, err := repo.HeadAuthorEpoch()
	if err != nil {
		t.Fatalf("HeadAuthorEpoch: %v", err)
	}
	if !ok {
		t.Fatal("HeadAuthorEpoch() ok = false, want true")
	}
	if want := int64(1704067200); epoch != want {
		t.Fatalf("HeadAuthorEpoch() = %d, want %d", epoch, want)
	}
}

func TestRecentSubjects(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "first", map[string]string{"a.txt": "one"})
	writeAndCommit(t, dir, "second", map[string]string{"b.txt": "two"})
	writeAndCommit(t, dir, "third", map[string]string{"c.txt": "three"})

	testCases := []struct {
		name  string
		limit int
		want  []string
	}{
		{"newest first, no limit truncation", 10, []string{"third", "second", "first"}},
		{"limit caps the result", 2, []string{"third", "second"}},
		{"limit of one", 1, []string{"third"}},
		{"limit of zero returns nil", 0, nil},
		{"negative limit returns nil", -5, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo, err := Open(dir)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			got, err := repo.RecentSubjects(testCase.limit)
			if err != nil {
				t.Fatalf("RecentSubjects: %v", err)
			}
			if len(got) != len(testCase.want) {
				t.Fatalf("RecentSubjects() = %v, want %v", got, testCase.want)
			}
			for idx, want := range testCase.want {
				if got[idx] != want {
					t.Fatalf("RecentSubjects()[%d] = %q, want %q", idx, got[idx], want)
				}
			}
		})
	}
}

func TestOpen_LinkedWorktree(t *testing.T) {
	t.Parallel()

	mainDir := t.TempDir()
	initRepo(t, mainDir)
	writeAndCommit(t, mainDir, "main commit", map[string]string{"a.txt": "one"})

	parent := t.TempDir()
	wtDir := filepath.Join(parent, "linked-wt")
	runGitOrFatal(t, mainDir, "worktree", "add", "-q", wtDir, "-b", "feature-branch")

	repo, err := Open(wtDir)
	if err != nil {
		t.Fatalf("Open(linked worktree): %v", err)
	}

	wantRoot, err := filepath.EvalSymlinks(wtDir)
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", wtDir, err)
	}
	gotRoot, err := filepath.EvalSymlinks(repo.Root())
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", repo.Root(), err)
	}
	if gotRoot != wantRoot {
		t.Fatalf("Root() = %q, want %q", gotRoot, wantRoot)
	}

	subjects, err := repo.RecentSubjects(1)
	if err != nil {
		t.Fatalf("RecentSubjects: %v", err)
	}
	if !slices.Equal(subjects, []string{"main commit"}) {
		t.Fatalf("RecentSubjects(1) = %v, want [main commit]", subjects)
	}
}

func TestCurrentBranch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		setup func(t *testing.T, dir string)
		want  string
	}{
		{
			name: "reports the checked-out branch",
			setup: func(t *testing.T, dir string) {
				t.Helper()
				writeAndCommit(t, dir, "init", map[string]string{"a.txt": "a"})
				runGitOrFatal(t, dir, "checkout", "-q", "-b", "feat/thing")
			},
			want: "feat/thing",
		},
		{
			name: "an unborn branch still names itself",
			setup: func(t *testing.T, dir string) {
				t.Helper()
				runGitOrFatal(t, dir, "checkout", "-q", "-b", "fix/unborn")
			},
			want: "fix/unborn",
		},
		{
			name: "a detached head names no branch",
			setup: func(t *testing.T, dir string) {
				t.Helper()
				writeAndCommit(t, dir, "init", map[string]string{"a.txt": "a"})
				runGitOrFatal(t, dir, "checkout", "-q", "--detach")
			},
			want: "",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			initRepo(t, dir)
			testCase.setup(t, dir)

			repo, err := Open(dir)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			got, err := repo.CurrentBranch()
			if err != nil {
				t.Fatalf("CurrentBranch: %v", err)
			}
			if got != testCase.want {
				t.Errorf("CurrentBranch() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestParseCommitLog(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		fields []string
		want   []Commit
	}{
		{name: "no output"},
		{
			name: "two commits with stats",
			fields: []string{
				"\x01aaa\x1f\x1ffirst", "\n2\t0\ta.go",
				"\x01bbb\x1faaa\x1fsecond", "\n1\t1\tb.go", "",
			},
			want: []Commit{
				{
					Hash:    "aaa",
					IsRoot:  true,
					Subject: "first",
					Files:   []NumstatEntry{{Path: "a.go", Added: 2}},
				},
				{
					Hash: "bbb", Subject: "second",
					Files: []NumstatEntry{{Path: "b.go", Added: 1, Deleted: 1}},
				},
			},
		},
		{
			name: "commit with no file changes",
			fields: []string{
				"\x01ccc\x1fbbb aaa\x1fmerge",
				"\x01ddd\x1fccc\x1ftail",
				"\n3\t0\td.go",
			},
			want: []Commit{
				{Hash: "ccc", Subject: "merge"},
				{Hash: "ddd", Subject: "tail", Files: []NumstatEntry{{Path: "d.go", Added: 3}}},
			},
		},
		{
			name:   "rename inside a commit",
			fields: []string{"\x01eee\x1fddd\x1fmove", "\n0\t0\t", "old.go", "new.go"},
			want: []Commit{{
				Hash: "eee", Subject: "move",
				Files: []NumstatEntry{{Path: "new.go", OldPath: "old.go"}},
			}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := parseCommitLog(testCase.fields)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("parseCommitLog() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestRangeCommits(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "root", map[string]string{"a.go": "a\n"})
	writeAndCommit(t, dir, "second", map[string]string{"b.go": "b\nb\n"})
	writeAndCommit(t, dir, "third", map[string]string{"c.go": "c\n"})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	testCases := []struct {
		name         string
		rng          string
		wantSubjects []string
		wantErr      bool
	}{
		{name: "oldest first", rng: "HEAD~2..HEAD", wantSubjects: []string{"second", "third"}},
		{name: "root is included", rng: "HEAD", wantSubjects: []string{"root", "second", "third"}},
		{name: "empty range", rng: "HEAD..HEAD"},
		{name: "unknown ref", rng: "nope..HEAD", wantErr: true},
		{name: "blank range", rng: "", wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			commits, err := repo.RangeCommits(testCase.rng)
			if (err != nil) != testCase.wantErr {
				t.Fatalf(
					"RangeCommits(%q) err = %v, want error=%v", testCase.rng, err, testCase.wantErr,
				)
			}
			var got []string
			for _, commit := range commits {
				got = append(got, commit.Subject)
			}
			if !reflect.DeepEqual(got, testCase.wantSubjects) {
				t.Fatalf("subjects = %v, want %v", got, testCase.wantSubjects)
			}
		})
	}
}

func TestRangeCommits_FilesPerCommit(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "root", map[string]string{"a.go": "a\n"})
	writeAndCommit(t, dir, "second", map[string]string{"b.go": "b\nb\n"})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	commits, err := repo.RangeCommits("HEAD")
	if err != nil {
		t.Fatalf("RangeCommits: %v", err)
	}
	want := [][]NumstatEntry{{{Path: "a.go", Added: 1}}, {{Path: "b.go", Added: 2}}}
	for idx, commit := range commits {
		if !reflect.DeepEqual(commit.Files, want[idx]) {
			t.Fatalf("commit %q files = %+v, want %+v", commit.Subject, commit.Files, want[idx])
		}
	}
}

func TestRangeCommits_IsRoot(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "root", map[string]string{"a.go": "a\n"})
	writeAndCommit(t, dir, "second", map[string]string{"b.go": "b\n"})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	commits, err := repo.RangeCommits("HEAD")
	if err != nil {
		t.Fatalf("RangeCommits: %v", err)
	}
	if len(commits) != 2 || !commits[0].IsRoot || commits[1].IsRoot {
		t.Fatalf("IsRoot flags = %+v, want root first only", commits)
	}
}

func TestRangeCommits_ErrorKeepsOnlyTheGitReason(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "root", map[string]string{"a.go": "a\n"})
	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	_, err = repo.RangeCommits("nope..HEAD")
	if err == nil {
		t.Fatal("RangeCommits() err = nil, want a read failure")
	}
	message := err.Error()
	for _, leaked := range []string{dir, "--numstat", "-C", "\n"} {
		if strings.Contains(message, leaked) {
			t.Fatalf("error %q leaks %q", message, leaked)
		}
	}
	if !strings.Contains(message, "fatal: ambiguous argument 'nope..HEAD'") {
		t.Fatalf("error %q lacks the git reason", message)
	}
}
