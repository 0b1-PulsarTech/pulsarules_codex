package mcp

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeModule(tb testing.TB, repoDir, rel, goVersion string) {
	tb.Helper()
	dir := filepath.Join(repoDir, rel)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		tb.Fatalf("mkdir %q: %v", dir, err)
	}
	text := "module example.test/acme/" + filepath.Base(dir) + "\n\ngo " + goVersion + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(text), 0o600); err != nil {
		tb.Fatalf("write go.mod in %q: %v", dir, err)
	}
}

func isolatedCache(tb testing.TB) string {
	tb.Helper()
	cache := tb.TempDir()
	tb.Setenv("XDG_CACHE_HOME", cache)
	return cache
}

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestGoWork_ListsEveryModuleOutsideTheRepo(t *testing.T) {
	cache := isolatedCache(t)
	repoDir := t.TempDir()
	writeModule(t, repoDir, "svc/orders", "1.22")
	writeModule(t, repoDir, "svc/billing", "1.24.2")

	path, err := GoWork(repoDir, []string{"svc/orders", "svc/billing"})
	if err != nil {
		t.Fatalf("GoWork: %v", err)
	}
	if !strings.HasPrefix(path, cache) || strings.HasPrefix(path, repoDir) {
		t.Errorf("go.work at %q, want under %q and outside %q", path, cache, repoDir)
	}
	raw, err := os.ReadFile(path) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read go.work: %v", err)
	}
	lines := strings.Fields(string(raw))
	for _, want := range []string{
		"go", "1.24.2", filepath.Join(repoDir, "svc/orders"), filepath.Join(repoDir, "svc/billing"),
	} {
		if !slices.Contains(lines, want) {
			t.Errorf("go.work lacks %q:\n%s", want, raw)
		}
	}
	if _, statErr := os.Stat(
		filepath.Join(repoDir, "go.work"),
	); !errors.Is(
		statErr,
		fs.ErrNotExist,
	) {
		t.Errorf("a go.work was written into the repo: %v", statErr)
	}
}

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestGoWork_NotNeeded(t *testing.T) {
	isolatedCache(t)
	repoDir := t.TempDir()
	writeModule(t, repoDir, "a", "1.22")
	writeModule(t, repoDir, "b", "1.22")
	testCases := []struct {
		name    string
		modules []string
		seed    func()
	}{
		{name: "one module", modules: []string{"a"}},
		{name: "no module"},
		{name: "a module without go.mod", modules: []string{"a", "missing"}},
		{
			name: "the repo owns a go.work", modules: []string{"a", "b"},
			seed: func() {
				if err := os.WriteFile(
					filepath.Join(repoDir, "go.work"),
					[]byte("go 1.22\n"),
					0o600,
				); err != nil {
					t.Fatalf("seed go.work: %v", err)
				}
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.seed != nil {
				testCase.seed()
			}
			path, err := GoWork(repoDir, testCase.modules)
			if err != nil || path != "" {
				t.Errorf("GoWork = %q, %v; want no file", path, err)
			}
		})
	}
}

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestGoWork_RemoveDeletesTheGeneratedDirectory(t *testing.T) {
	isolatedCache(t)
	repoDir := t.TempDir()
	writeModule(t, repoDir, "a", "1.22")
	writeModule(t, repoDir, "b", "1.22")
	path, err := GoWork(repoDir, []string{"a", "b"})
	if err != nil || path == "" {
		t.Fatalf("GoWork = %q, %v", path, err)
	}
	if err = RemoveGoWork(repoDir); err != nil {
		t.Fatalf("RemoveGoWork: %v", err)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("go.work still there: %v", statErr)
	}
	if err = RemoveGoWork(repoDir); err != nil {
		t.Errorf("a second RemoveGoWork: %v", err)
	}
}

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestGoWork_ModuleWithoutGoLineStaysInUse(t *testing.T) {
	isolatedCache(t)
	repoDir := t.TempDir()
	writeModule(t, repoDir, "new", "1.22")
	bare := filepath.Join(repoDir, "old")
	if err := os.MkdirAll(bare, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(bare, "go.mod"), []byte("module example.test/acme/old\n"), 0o600,
	); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	testCases := []struct {
		name    string
		modules []string
		wantGo  string
	}{
		{name: "next to a newer module", modules: []string{"new", "old"}, wantGo: "1.22"},
		{name: "two without a go line", modules: []string{"old", "old"}, wantGo: "1.16"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			path, err := GoWork(repoDir, testCase.modules)
			if err != nil || path == "" {
				t.Fatalf("GoWork = %q, %v; want a go.work", path, err)
			}
			raw, readErr := os.ReadFile(path) //nolint:gosec // temp dir.
			if readErr != nil {
				t.Fatalf("read go.work: %v", readErr)
			}
			fields := strings.Fields(string(raw))
			if !slices.Contains(fields, bare) || !slices.Contains(fields, testCase.wantGo) {
				t.Errorf("go.work = %q, want use %q and go %s", raw, bare, testCase.wantGo)
			}
		})
	}
}

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestGoWork_KeyFollowsSymlinks(t *testing.T) {
	isolatedCache(t)
	repoDir := t.TempDir()
	writeModule(t, repoDir, "a", "1.22")
	writeModule(t, repoDir, "b", "1.22")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(repoDir, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	direct, err := GoWork(repoDir, []string{"a", "b"})
	if err != nil {
		t.Fatalf("GoWork direct: %v", err)
	}
	viaLink, err := GoWork(link, []string{"a", "b"})
	if err != nil {
		t.Fatalf("GoWork via link: %v", err)
	}
	if direct != viaLink {
		t.Errorf("go.work paths differ: %q via the real path, %q via the link", direct, viaLink)
	}
}

//nolint:paralleltest // isolatedCache needs t.Setenv, which bars t.Parallel.
func TestGoWork_DropsAStaleFileWhenModulesFallBelowTwo(t *testing.T) {
	isolatedCache(t)
	repoDir := t.TempDir()
	writeModule(t, repoDir, "a", "1.22")
	writeModule(t, repoDir, "b", "1.22")
	path, err := GoWork(repoDir, []string{"a", "b"})
	if err != nil || path == "" {
		t.Fatalf("GoWork = %q, %v", path, err)
	}
	if err = os.Remove(filepath.Join(repoDir, "b", "go.mod")); err != nil {
		t.Fatalf("remove go.mod: %v", err)
	}
	again, err := GoWork(repoDir, []string{"a", "b"})
	if err != nil || again != "" {
		t.Fatalf("GoWork = %q, %v; want none", again, err)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("the stale go.work is still there: %v", statErr)
	}
}
