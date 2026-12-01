package projectfacts

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func goProject(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.test/acme\n\ngo 1.27\n")
	writeFile(t, filepath.Join(root, "main.go"), "package main\n")
	return root
}

func TestNew_FactsAreMemoisedPerResolver(t *testing.T) {
	t.Parallel()

	root := goProject(t)
	res := New(Inputs{Root: root})

	first, err := res.Languages()
	if err != nil {
		t.Fatalf("Languages() = %v", err)
	}
	if err = os.Remove(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	second, err := res.Languages()
	if err != nil {
		t.Fatalf("Languages() again = %v", err)
	}
	if !first.Has("go") || !second.Has("go") {
		t.Errorf("second call lost go: first %v second %v", first.Set.Sorted(), second.Set.Sorted())
	}
}
