package disktest

import (
	"path/filepath"
	"testing"
)

func PhysicalTempDir(tb testing.TB) string {
	tb.Helper()
	// The darwin temp root is a symlink, while git, pwd and EvalSymlinks report its target.
	dir, err := filepath.EvalSymlinks(tb.TempDir())
	if err != nil {
		tb.Fatalf("resolve temp dir: %v", err)
	}
	return dir
}
