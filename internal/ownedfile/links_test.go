package ownedfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFollowLinks(t *testing.T) {
	t.Parallel()

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	physical, shared := filepath.Join(
		root,
		"real",
		"project",
	), filepath.Join(
		root,
		"real",
		"shared",
	)
	for _, dir := range []string{physical, shared, filepath.Join(root, "shared")} {
		if err = os.MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	linked := filepath.Join(root, "linked")
	if err = os.Symlink(physical, linked); err != nil {
		t.Fatalf("symlink directory: %v", err)
	}
	if err = os.Symlink("../shared/AGENTS.md", filepath.Join(physical, "AGENTS.md")); err != nil {
		t.Fatalf("symlink file: %v", err)
	}
	got, want := followLinks(filepath.Join(linked, "AGENTS.md")), filepath.Join(shared, "AGENTS.md")
	if got != want {
		t.Errorf(
			"followLinks = %q, want %q: a dangling link counts from where it really is",
			got,
			want,
		)
	}
}
