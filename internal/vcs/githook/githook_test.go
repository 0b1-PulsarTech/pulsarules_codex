package githook

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func TestInstall(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}

	hooks := []string{"commit-msg", "pre-commit"}
	if _, err := Install(dir, hooks, Options{}); err != nil {
		t.Fatalf("Install: %v", err)
	}

	for _, name := range hooks {
		path := filepath.Join(dir, ".git", "hooks", name)
		hookContent, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if !strings.Contains(string(hookContent), "pulsarules_cli") {
			t.Errorf("%s: missing binary reference", name)
		}
		stat, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		if stat.Mode()&0o111 == 0 {
			t.Errorf("%s: not executable", name)
		}
	}
}

func TestInstall_NoHooks(t *testing.T) {
	t.Parallel()

	if _, err := Install(t.TempDir(), nil, Options{}); err != nil {
		t.Fatalf("Install with nil should succeed: %v", err)
	}
}

func TestInstall_UnknownHook(t *testing.T) {
	t.Parallel()

	_, err := Install(t.TempDir(), []string{"nonexistent"}, Options{})
	if err == nil {
		t.Fatal("expected error for unknown hook")
	}
}

func TestInstall_NoGitDir(t *testing.T) {
	t.Parallel()

	_, err := Install(t.TempDir(), []string{"commit-msg"}, Options{})
	if err != nil {
		t.Fatalf("expected dir to be created: %v", err)
	}
}

func TestInstall_OwnReadOnlyHook(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git", "hooks")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	preCommit := filepath.Join(dir, ".git", "hooks", "pre-commit")
	oldOurs := "#!/bin/sh\n# " + ownedfile.Marker + "\necho old\n"
	if err := os.WriteFile(preCommit, []byte(oldOurs), 0o500); err != nil {
		t.Fatalf("write old hook: %v", err)
	}

	ledger, err := Install(dir, []string{"pre-commit"}, Options{})
	if err != nil {
		t.Fatalf("Install over read-only hook: %v", err)
	}
	if len(ledger.BackedUp) != 0 {
		t.Errorf("backedUp = %v, want none (the old hook was ours)", ledger.BackedUp)
	}

	updatedContent, err := os.ReadFile(preCommit)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.Contains(string(updatedContent), "governance") {
		t.Errorf("hook not updated: %s", updatedContent)
	}
}

func TestInstall_ForeignHookBackup(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git", "hooks")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	preCommit := filepath.Join(dir, ".git", "hooks", "pre-commit")
	foreign := "#!/bin/sh\nnpx lint-staged\n"
	if err := os.WriteFile(preCommit, []byte(foreign), 0o755); err != nil {
		t.Fatalf("seed foreign hook: %v", err)
	}

	ledger, err := Install(dir, []string{"pre-commit"}, Options{})
	if err != nil {
		t.Fatalf("Install over foreign hook: %v", err)
	}
	backupPath := preCommit + ownedfile.BackupSuffix
	wantMsg := ownedfile.BackupMessage(preCommit, backupPath)
	if len(ledger.BackedUp) != 1 || ledger.BackedUp[0] != wantMsg {
		t.Fatalf("backedUp = %v, want [%q]", ledger.BackedUp, wantMsg)
	}

	gotBackup, err := os.ReadFile(backupPath) //nolint:gosec // test fixture.
	if err != nil {
		t.Fatalf("read backup: %v", err)
	}
	if string(gotBackup) != foreign {
		t.Errorf("backup content = %q, want %q", gotBackup, foreign)
	}

	installedContent, err := os.ReadFile(preCommit)
	if err != nil {
		t.Fatalf("read installed hook: %v", err)
	}
	if !strings.Contains(string(installedContent), "governance") {
		t.Errorf("hook not installed: %s", installedContent)
	}
}

func TestInstall_ExistingBackupNextSlot(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	preCommit := filepath.Join(dir, ".git", "hooks", "pre-commit")
	current := "#!/bin/sh\nnpx lint-staged --current\n"
	seedFile(t, preCommit, current, 0o755)
	priorBackup := preCommit + ownedfile.BackupSuffix
	priorContent := "#!/bin/sh\nnpx lint-staged --even-older\n"
	seedFile(t, priorBackup, priorContent, 0o600)

	ledger, err := Install(dir, []string{"pre-commit"}, Options{})
	if err != nil {
		t.Fatalf("Install over foreign hook: %v", err)
	}
	newBackup := preCommit + ownedfile.BackupSuffix + ".1"
	wantMsg := ownedfile.BackupMessage(preCommit, newBackup)
	if len(ledger.BackedUp) != 1 || ledger.BackedUp[0] != wantMsg {
		t.Fatalf("backedUp = %v, want [%q]", ledger.BackedUp, wantMsg)
	}
	assertContent(t, priorBackup, priorContent)
	assertContent(t, newBackup, current)
}

func seedFile(tb testing.TB, path, content string, mode os.FileMode) {
	tb.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tb.Fatalf("mkdir %q: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		tb.Fatalf("seed %q: %v", path, err)
	}
}

func assertContent(tb testing.TB, path, want string) {
	tb.Helper()

	got, err := os.ReadFile(path) //nolint:gosec // test fixture.
	if err != nil {
		tb.Fatalf("read %q: %v", path, err)
	}
	if string(got) != want {
		tb.Errorf("%q content = %q, want %q", path, got, want)
	}
}

func assertMissing(tb testing.TB, path string) {
	tb.Helper()

	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		tb.Errorf("expected %q to be absent, stat err = %v", path, err)
	}
}

func TestUninstall_FingerprintedHooks(
	t *testing.T,
) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}
	if _, err := Install(dir, []string{"commit-msg", "pre-commit"}, Options{}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := InstallBinary(dir); err != nil {
		t.Fatalf("InstallBinary: %v", err)
	}
	foreign := filepath.Join(dir, ".git", "hooks", "pre-push")
	seedFile(t, foreign, "#!/bin/sh\necho mine\n", 0o700)

	res, err := Uninstall(dir)
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	wantRemoved := []string{"commit-msg", "pre-commit"}
	for _, name := range wantRemoved {
		assertMissing(t, filepath.Join(dir, ".git", "hooks", name))
	}
	if len(res.Removed) != len(wantRemoved) {
		t.Errorf("removed = %v, want 2 hooks", res.Removed)
	}
	assertMissing(t, filepath.Join(dir, ".git", "hooks", "pulsarules_cli"))
	if _, statErr := os.Stat(foreign); statErr != nil {
		t.Errorf("expected foreign pre-push hook to survive, stat err = %v", statErr)
	}
}

func TestUninstall_FailureNamesTheHook(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	hookPath := filepath.Join(dir, ".git", "hooks", "commit-msg")
	if err := os.MkdirAll(hookPath, 0o755); err != nil {
		t.Fatalf("seed a directory in place of the hook: %v", err)
	}

	_, err := Uninstall(dir)
	want := `uninstall hook "commit-msg": check "` + hookPath + `": read "` + hookPath +
		`": read ` + hookPath + `: is a directory`
	if err == nil || err.Error() != want {
		t.Fatalf("Uninstall err = %v, want %q", err, want)
	}
}

func TestUninstall_UntouchedDirSucceeds(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := Uninstall(dir); err != nil {
		t.Fatalf("Uninstall on untouched dir: %v", err)
	}
}

func TestUninstall_RestoresBackup(
	t *testing.T,
) {
	t.Parallel()

	dir := t.TempDir()
	preCommit := filepath.Join(dir, ".git", "hooks", "pre-commit")
	foreign := "#!/bin/sh\nnpx lint-staged\n"
	seedFile(t, preCommit, foreign, 0o755)
	if _, err := Install(dir, []string{"pre-commit"}, Options{}); err != nil {
		t.Fatalf("Install: %v", err)
	}

	res, err := Uninstall(dir)
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if len(res.Removed) != 1 || res.Removed[0] != "pre-commit" {
		t.Fatalf("removed = %v, want [pre-commit]", res.Removed)
	}
	wantMsg := ownedfile.RestoreMessage(preCommit)
	if len(res.Restored) != 1 || res.Restored[0] != wantMsg {
		t.Fatalf("restored = %v, want [%q]", res.Restored, wantMsg)
	}
	assertContent(t, preCommit, foreign)
	assertMissing(t, preCommit+ownedfile.BackupSuffix)
}

func TestHookNames(t *testing.T) {
	t.Parallel()

	names := HookNames()
	if len(names) == 0 {
		t.Fatal("expected at least one hook name")
	}
	hasCommitMsg := false
	for _, name := range names {
		if name == "commit-msg" {
			hasCommitMsg = true
		}
	}
	if !hasCommitMsg {
		t.Error("expected commit-msg in hook names")
	}
}
