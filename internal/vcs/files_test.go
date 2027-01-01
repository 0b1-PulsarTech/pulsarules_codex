package vcs

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func mergeConflict(t *testing.T, dir string) {
	t.Helper()
	writeAndCommit(t, dir, "base", map[string]string{"c.go": "base\n"})
	vcstest.Git(t, dir, "checkout", "-q", "-b", "other")
	writeAndCommit(t, dir, "other", map[string]string{"c.go": "other\n"})
	vcstest.Git(t, dir, "checkout", "-q", "-")
	writeAndCommit(t, dir, "main", map[string]string{"c.go": "main\n"})
	_, _ = vcstest.Try(t, dir, "merge", "--no-ff", "--no-edit", "other")
	unmerged, err := vcstest.Try(t, dir, "ls-files", "-u")
	if err != nil || len(unmerged) == 0 {
		t.Fatalf("merge: expected unmerged entries, got %q (%v)", unmerged, err)
	}
}

func setupIgnoredDir(t *testing.T, dir string) {
	t.Helper()
	writeAndCommit(t, dir, "init", map[string]string{
		".gitignore": "docs/local/\n",
		"a.go":       "package a\n",
	})
	writeFile(t, dir, "docs/local/PLAN.md", "x")
	writeFile(t, dir, "docs/keep.md", "x")
}

func setupDeleted(t *testing.T, dir string) {
	t.Helper()
	writeAndCommit(t, dir, "init", map[string]string{"a.go": "x", "gone.go": "x"})
	if err := os.Remove(filepath.Join(dir, "gone.go")); err != nil {
		t.Fatalf("remove: %v", err)
	}
}

func setupNestedIgnore(t *testing.T, dir string) {
	t.Helper()
	writeAndCommit(t, dir, "init", map[string]string{
		"sub/.gitignore": "secret.txt\n",
		"sub/a.go":       "x",
	})
	writeFile(t, dir, "sub/secret.txt", "x")
	writeFile(t, dir, "secret.txt", "x")
}

func setupGitlink(t *testing.T, dir string) {
	t.Helper()
	writeAndCommit(t, dir, "init", map[string]string{"a.go": "x"})
	if err := os.MkdirAll(filepath.Join(dir, "sm"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	vcstest.Git(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,1111111111111111111111111111111111111111,sm")
}

func setupUnicode(t *testing.T, dir string) {
	t.Helper()
	writeAndCommit(t, dir, "init", map[string]string{"my dir/a b.go": "x"})
	writeFile(t, dir, "caf\u00e9/\u65e5\u672c.go", "x")
}

type listFilesCase struct {
	name    string
	noRepo  bool
	setup   func(t *testing.T, dir string)
	want    []string
	wantErr bool
}

func listFilesCases() []listFilesCase {
	return []listFilesCase{
		{
			name:  "ignored directory is excluded",
			setup: setupIgnoredDir,
			want:  []string{".gitignore", "a.go", "docs/keep.md"},
		},
		{
			name: "untracked file is included",
			setup: func(t *testing.T, dir string) {
				t.Helper()
				writeAndCommit(t, dir, "init", map[string]string{"a.go": "package a\n"})
				writeFile(t, dir, "b/new.go", "package b\n")
			},
			want: []string{"a.go", "b/new.go"},
		},
		{
			name:  "deleted tracked file is dropped",
			setup: setupDeleted,
			want:  []string{"a.go"},
		},
		{
			name:  "nested gitignore applies",
			setup: setupNestedIgnore,
			want:  []string{"secret.txt", "sub/.gitignore", "sub/a.go"},
		},
		{
			name:  "unmerged path is listed once",
			setup: mergeConflict,
			want:  []string{"c.go"},
		},
		{
			name:  "gitlink is dropped",
			setup: setupGitlink,
			want:  []string{"a.go"},
		},
		{
			name:  "spaces and unicode survive",
			setup: setupUnicode,
			want:  []string{"caf\u00e9/\u65e5\u672c.go", "my dir/a b.go"},
		},
		{
			name:    "outside a repository fails",
			noRepo:  true,
			setup:   func(t *testing.T, dir string) { t.Helper() },
			wantErr: true,
		},
	}
}

func TestRepository_ListFiles(t *testing.T) {
	t.Parallel()

	testCases := listFilesCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if !testCase.noRepo {
				initRepo(t, dir)
				vcstest.Git(t, dir, "config", "core.excludesFile", os.DevNull)
			}
			testCase.setup(t, dir)

			got, err := (&Repository{root: dir}).ListFiles()
			if (err != nil) != testCase.wantErr {
				t.Fatalf("ListFiles err = %v, wantErr %v", err, testCase.wantErr)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ListFiles = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestRepository_ListFiles_KeepsAClosedDirectory(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root enters a directory with no permission")
	}
	dir := t.TempDir()
	initRepo(t, dir)
	closed := filepath.Join(dir, "closed")
	if err := os.MkdirAll(closed, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(closed, "a.go"),
		[]byte("package a\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
	vcstest.Git(t, dir, "add", "-A")
	if err := os.Chmod(closed, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0o700) })
	got, err := (&Repository{root: dir}).ListFiles()
	if err != nil {
		t.Fatalf("ListFiles: %v", err)
	}
	if want := []string{"closed/a.go"}; !slices.Equal(got, want) {
		t.Errorf("ListFiles = %q, want %q", got, want)
	}
}
