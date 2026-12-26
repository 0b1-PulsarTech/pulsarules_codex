package disktest

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func ReadFile(tb testing.TB, path string) string {
	tb.Helper()
	body, err := fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
	if err != nil {
		tb.Fatalf("read %q: %v", path, err)
	}
	return string(body)
}

func PhysicalTempDir(tb testing.TB) string {
	tb.Helper()
	// The darwin temp root is a symlink, while git, pwd and EvalSymlinks report its target.
	dir, err := filepath.EvalSymlinks(tb.TempDir())
	if err != nil {
		tb.Fatalf("resolve temp dir: %v", err)
	}
	return dir
}
