package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAntigravityInstall_WiresHooks(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		global bool
		root   string
	}{
		{name: "project", root: ".agents"},
		{name: "global", global: true, root: ".gemini/config"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.NoHooks, ctx.Global = false, testCase.global
			report, err := (antigravityTarget{}).Install(ctx)
			if err != nil {
				t.Fatalf("Install: %v", err)
			}
			if hasWarning(report.Notes, "hooks: not supported") {
				t.Errorf("Notes = %q, want hooks installed", report.Notes)
			}
			root := filepath.Join(base, testCase.root)
			config, readErr := os.ReadFile(
				filepath.Join(root, "hooks.json"),
			) //nolint:gosec // test.
			if readErr != nil || !strings.Contains(string(config), `"pulsarules"`) {
				t.Fatalf("hooks.json = %q (%v), want our hook wired", config, readErr)
			}
			for _, want := range []string{"hooks/skill-router-reminder.sh", "bin/pulsarules_cli"} {
				if !exists(t, filepath.Join(root, want)) {
					t.Errorf("missing %s", want)
				}
			}
			if _, err = (antigravityTarget{}).Uninstall(UninstallContext{
				Base: base, Global: testCase.global,
			}); err != nil {
				t.Fatalf("Uninstall: %v", err)
			}
			left := base
			if testCase.global {
				left = root
			}
			if entries, _ := os.ReadDir(left); len(entries) != 0 {
				t.Errorf("%s after uninstall = %v, want it empty", left, entries)
			}
		})
	}
}

func TestAntigravityUninstall_RestoresAUserHooksFile(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	hooks := filepath.Join(base, ".gemini/config/hooks.json")
	const mine = "{\n   \"lint\": {\"Stop\": [{\"command\": \"./lint.sh\"}]}\n}\n"
	seedFile(t, hooks, mine)
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.NoHooks, ctx.Global = false, true
	if _, err := (antigravityTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	merged, _ := os.ReadFile(hooks) //nolint:gosec // test.
	if !strings.Contains(string(merged), `"pulsarules"`) {
		t.Fatalf("hooks.json = %q, want our hook merged in", merged)
	}
	if _, err := (antigravityTarget{}).Uninstall(
		UninstallContext{Base: base, Global: true},
	); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if got, err := os.ReadFile(hooks); err != nil || string(got) != mine { //nolint:gosec // test.
		t.Errorf("hooks.json = %q (%v), want %q byte for byte", got, err, mine)
	}
}

func TestAntigravityInstall_NotesThePreEditGuidanceLimit(t *testing.T) {
	t.Parallel()

	ctx := newTestContext(t, t.TempDir(), []string{"go-style"})
	ctx.NoHooks = false
	report, err := (antigravityTarget{}).Install(ctx)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !hasWarning(report.Notes, "the model may not see") {
		t.Errorf("Notes = %q, want the pre-edit guidance limit", report.Notes)
	}
}

func TestAntigravityInstall_NoHooksLeavesNoHooksFile(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	if _, err := (antigravityTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if exists(t, filepath.Join(base, ".agents/hooks.json")) {
		t.Error("--no-hooks still wrote hooks.json")
	}
}
