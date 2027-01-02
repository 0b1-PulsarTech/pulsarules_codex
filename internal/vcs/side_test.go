package vcs

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestSide_String(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		side Side
		want string
	}{
		{"head", Head, "HEAD"},
		{"staged", Staged, "staged"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.side.String(); got != testCase.want {
				t.Fatalf("String() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRepository_AbsentFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	lib := filepath.Join(dir, "lib")
	if err := os.Mkdir(lib, 0o750); err != nil {
		t.Fatal(err)
	}
	initRepo(t, lib)
	vcstest.Git(t, lib, "commit", "-q", "--allow-empty", "-m", "x")
	for _, name := range []string{"gone.go", "here.go"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	vcstest.Git(t, dir, "add", "-A")
	repo := &Repository{root: dir}
	if got, err := repo.AbsentFiles(); err != nil || len(got) != 0 {
		t.Fatalf("absent = %v, %v, want none", got, err)
	}
	for _, path := range []string{filepath.Join(dir, "gone.go"), filepath.Join(lib, ".git")} {
		if err := os.RemoveAll(path); err != nil {
			t.Fatal(err)
		}
	}
	got, err := repo.AbsentFiles()
	if want := []string{"gone.go", "lib/"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("absent = %v, %v, want %v", got, err, want)
	}
	if _, err = (&Repository{root: t.TempDir()}).AbsentFiles(); err == nil {
		t.Error("outside a repository: no error")
	}
}
