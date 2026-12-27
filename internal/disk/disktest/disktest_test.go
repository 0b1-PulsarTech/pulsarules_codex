package disktest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestPhysicalTempDir(t *testing.T) {
	target, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err = os.Symlink(target, link); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP", "GOTMPDIR"} {
		t.Setenv(name, link)
	}
	t.Run("a linked temp root", func(t *testing.T) {
		if got := PhysicalTempDir(t); !strings.HasPrefix(got, target+string(filepath.Separator)) {
			t.Fatalf("PhysicalTempDir() = %q, want it under %q", got, target)
		}
	})
}
