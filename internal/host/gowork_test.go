package host

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func twoModuleProject(tb testing.TB) Context {
	tb.Helper()
	base := tb.TempDir()
	for _, rel := range []string{"a", "b"} {
		dir := filepath.Join(base, rel)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			tb.Fatalf("mkdir %q: %v", dir, err)
		}
		text := "module example.test/acme/" + rel + "\n\ngo 1.22\n"
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(text), 0o600); err != nil {
			tb.Fatalf("write go.mod: %v", err)
		}
	}
	ctx := newTestContext(tb, base, []string{"go-style"})
	ctx.NoMCP = false
	ctx.Languages = detect.NewSet(language.Go)
	ctx.GoModules = []string{"a", "b"}
	return ctx
}

func installBoth(tb testing.TB, ctx Context) (warnings []string) {
	tb.Helper()
	for _, target := range []Target{claudeTarget{}, codexTarget{}} {
		report, err := target.Install(ctx)
		if err != nil {
			tb.Fatalf("%s install: %v", target.Name(), err)
		}
		warnings = append(warnings, report.Warnings...)
	}
	return warnings
}

func uninstallBoth(tb testing.TB, ctx Context, targets ...Target) (warnings []string) {
	tb.Helper()
	for _, target := range targets {
		report, err := target.Uninstall(UninstallContext{Index: ctx.Index, Base: ctx.Base})
		if err != nil {
			tb.Fatalf("%s uninstall: %v", target.Name(), err)
		}
		warnings = append(warnings, report.Warnings...)
	}
	return warnings
}

func goWorkOf(tb testing.TB, base string) string {
	tb.Helper()
	raw, err := os.ReadFile(
		filepath.Join(base, ".codex", "config.toml"),
	) //nolint:gosec // temp dir.
	if err != nil {
		tb.Fatalf("read config.toml: %v", err)
	}
	_, rest, found := strings.Cut(string(raw), `GOWORK = "`)
	path, _, closed := strings.Cut(rest, `"`)
	if !found || !closed {
		tb.Fatalf("config.toml names no GOWORK:\n%s", raw)
	}
	return path
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestUninstall_GoWorkStaysWhileAnotherHostNamesIt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fakeGoplsOnPath(t)
	ctx := twoModuleProject(t)
	installBoth(t, ctx)
	path := goWorkOf(t, ctx.Base)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("go.work missing after install: %v", err)
	}

	uninstallBoth(t, ctx, claudeTarget{})
	if _, err := os.Stat(path); err != nil {
		t.Errorf("claude uninstall removed the go.work codex still names: %v", err)
	}
	uninstallBoth(t, ctx, codexTarget{})
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("go.work still there after both uninstalls: %v", err)
	}
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestInstallAndUninstall_BlockedCacheIsOnlyAWarning(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	for _, name := range []string{"pulsarules", "pulsarules_cli"} {
		if err := os.WriteFile(filepath.Join(cache, name), []byte("file"), 0o600); err != nil {
			t.Fatalf("block %s: %v", name, err)
		}
	}
	fakeGoplsOnPath(t)
	ctx := twoModuleProject(t)

	warnings := installBoth(t, ctx)
	if !strings.Contains(strings.Join(warnings, "\n"), "go.work for gopls not generated") {
		t.Errorf("install warnings = %q, want the go.work warning", warnings)
	}
	uninstallBoth(t, ctx, claudeTarget{}, codexTarget{})
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestUninstall_FailedGoWorkRemovalWarns(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	fakeGoplsOnPath(t)
	ctx := twoModuleProject(t)
	installBoth(t, ctx)
	parent := filepath.Dir(filepath.Dir(goWorkOf(t, ctx.Base)))
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })

	warnings := uninstallBoth(t, ctx, claudeTarget{}, codexTarget{})
	if !strings.Contains(strings.Join(warnings, "\n"), "could not remove the generated go.work") {
		t.Errorf("uninstall warnings = %q, want the removal warning", warnings)
	}
}
