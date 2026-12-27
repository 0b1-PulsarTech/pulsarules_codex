package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func TestWriteFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	nested := filepath.Join(dir, "a", "b", "skill.md")
	if err := writeFile(nested, "hello"); err != nil {
		t.Fatalf("writeFile: %v", err)
	}
	got, err := os.ReadFile(nested) //nolint:gosec // path is under the test's temp dir.
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(got) != "hello" {
		t.Errorf("content = %q, want %q", got, "hello")
	}

	blocker := filepath.Join(dir, "file")
	if err = os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed blocker: %v", err)
	}
	if err = writeFile(filepath.Join(blocker, "child.md"), "y"); err == nil {
		t.Error("expected error writing under a file, got nil")
	}
}

func TestWrite_BacksUpForeignDir(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	dir := filepath.Join(dest, "security")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	docPath := filepath.Join(dir, "SKILL.md")
	foreign := "# My own security notes\nDo not touch.\n"
	if err := os.WriteFile(docPath, []byte(foreign), 0o600); err != nil {
		t.Fatalf("seed foreign doc: %v", err)
	}

	backedUp, err := Write(
		dir,
		"SKILL.md",
		"# rendered body\n"+ownedfile.Marker+"\n",
		gitignore.ModeGitignore,
	)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	backupPath := docPath + ownedfile.BackupSuffix
	wantMsg := ownedfile.BackupMessage(docPath, backupPath)
	if len(backedUp) != 1 || backedUp[0] != wantMsg {
		t.Fatalf("backedUp = %v, want [%q]", backedUp, wantMsg)
	}
	got, readErr := os.ReadFile(backupPath) //nolint:gosec // test fixture.
	if readErr != nil {
		t.Fatalf("read backup: %v", readErr)
	}
	if string(got) != foreign {
		t.Errorf("backup content = %q, want %q", got, foreign)
	}
	installed, readErr := os.ReadFile(docPath) //nolint:gosec // test fixture.
	if readErr != nil {
		t.Fatalf("read installed doc: %v", readErr)
	}
	if !strings.Contains(string(installed), ownedfile.Marker) {
		t.Errorf("installed doc missing marker: %q", installed)
	}
}

func TestWrite_OwnDirOverwrittenWithoutBackup(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	dir := filepath.Join(dest, "go-style")
	body := "# go-style\n" + ownedfile.Marker + "\nfirst render\n"
	if _, err := Write(dir, "SKILL.md", body, gitignore.ModeGitignore); err != nil {
		t.Fatalf("first Write: %v", err)
	}

	updated := "# go-style\n" + ownedfile.Marker + "\nsecond render\n"
	backedUp, err := Write(dir, "SKILL.md", updated, gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("second Write: %v", err)
	}
	if len(backedUp) != 0 {
		t.Errorf("backedUp = %v, want none (the dir was already ours)", backedUp)
	}
	got, readErr := os.ReadFile(filepath.Join(dir, "SKILL.md")) //nolint:gosec // test fixture.
	if readErr != nil {
		t.Fatalf("read doc: %v", readErr)
	}
	if string(got) != updated {
		t.Errorf("doc content = %q, want %q", got, updated)
	}
	if _, statErr := os.Stat(
		filepath.Join(dir, "SKILL.md"+ownedfile.BackupSuffix),
	); statErr == nil {
		t.Error("expected no backup file to exist")
	}
}

func TestWrite_NextNumberedSlot(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "security")
	docPath := filepath.Join(dir, "SKILL.md")
	current := "# current foreign notes\n"
	seedFile(t, docPath, current)
	priorBackup := docPath + ownedfile.BackupSuffix
	priorContent := "# an even earlier version of the user's notes\n"
	seedFile(t, priorBackup, priorContent)

	backedUp, err := Write(
		dir,
		"SKILL.md",
		"# rendered body\n"+ownedfile.Marker+"\n",
		gitignore.ModeGitignore,
	)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	newBackup := docPath + ownedfile.BackupSuffix + ".1"
	assertIDs(t, "backedUp", backedUp, ownedfile.BackupMessage(docPath, newBackup))
	disktest.AssertContent(t, priorBackup, priorContent)
	disktest.AssertContent(t, newBackup, current)
}

func TestWrite_PreMarkerDoc(t *testing.T) {
	t.Parallel()

	dest := t.TempDir()
	dir := filepath.Join(dest, "go-style")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	docPath := filepath.Join(dir, "SKILL.md")
	legacyDoc := "# go-style\nno marker here\n"
	if err := os.WriteFile(docPath, []byte(legacyDoc), 0o600); err != nil {
		t.Fatalf("seed legacy doc: %v", err)
	}
	gitignorePath := filepath.Join(dir, ".gitignore")
	legacyGitignore := "SKILL.md\n.gitignore\n"
	if err := os.WriteFile(gitignorePath, []byte(legacyGitignore), 0o600); err != nil {
		t.Fatalf("seed legacy gitignore: %v", err)
	}

	backedUp, err := Write(
		dir,
		"SKILL.md",
		"# go-style\n"+ownedfile.Marker+"\n",
		gitignore.ModeGitignore,
	)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	wantDocMsg := ownedfile.BackupMessage(docPath, docPath+ownedfile.BackupSuffix)
	wantGitignoreMsg := ownedfile.BackupMessage(gitignorePath, gitignorePath+ownedfile.BackupSuffix)
	if len(backedUp) != 2 || backedUp[0] != wantDocMsg || backedUp[1] != wantGitignoreMsg {
		t.Fatalf(
			"backedUp = %v, want [%q %q] (the legacy fingerprint no longer proves ownership)",
			backedUp, wantDocMsg, wantGitignoreMsg,
		)
	}
	got, readErr := os.ReadFile(docPath + ownedfile.BackupSuffix) //nolint:gosec // test fixture.
	if readErr != nil {
		t.Fatalf("read doc backup: %v", readErr)
	}
	if string(got) != legacyDoc {
		t.Errorf("doc backup content = %q, want %q", got, legacyDoc)
	}
}

func TestWrite_GitignoreFailure(t *testing.T) {
	t.Parallel()

	target := filepath.Join(t.TempDir(), "skill")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatalf("mkdir target: %v", err)
	}
	const sentinel = "# " + ownedfile.Marker + "\nprevious body\n"
	docPath := filepath.Join(target, "SKILL.md")
	if err := os.WriteFile(docPath, []byte(sentinel), 0o600); err != nil {
		t.Fatalf("seed doc: %v", err)
	}
	if err := os.Chmod(target, 0o500); err != nil {
		t.Fatalf("chmod read-only: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(target, 0o700) })

	if _, err := Write(target, "SKILL.md", "new body", gitignore.ModeGitignore); err == nil {
		t.Skip("directory permissions are not enforced for this user")
	}
	got, err := os.ReadFile(docPath) //nolint:gosec // test fixture path.
	if err != nil {
		t.Fatalf("read doc: %v", err)
	}
	if string(got) != sentinel {
		t.Errorf(
			"doc was rewritten before the ignore landed: content = %q, want %q", got, sentinel,
		)
	}
}

func TestWrite_KeepsUserGitignoreLines(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "go-style")
	body := "# go-style\n" + ownedfile.Marker + "\n"
	mustWrite(t, dir, body)
	ignorePath := filepath.Join(dir, ".gitignore")
	rendered, err := os.ReadFile(ignorePath) //nolint:gosec // test fixture.
	if err != nil {
		t.Fatalf("read gitignore: %v", err)
	}
	userLines := string(rendered) + "mine/\n"
	if err = os.WriteFile(ignorePath, []byte(userLines), 0o600); err != nil {
		t.Fatalf("add user line: %v", err)
	}

	backedUp, err := Write(dir, "SKILL.md", body, gitignore.ModeGitignore)
	if err != nil {
		t.Fatalf("second Write: %v", err)
	}
	if len(backedUp) != 0 {
		t.Errorf("backedUp = %v, want none", backedUp)
	}
	disktest.AssertContent(t, ignorePath, userLines)
}

func TestWrite_ExcludeModeWritesNoGitignore(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if _, err := Write(
		dir,
		"SKILL.md",
		"# body\n"+ownedfile.Marker+"\n",
		gitignore.ModeExclude,
	); err != nil {
		t.Fatalf("Write: %v", err)
	}
	assertPresent(t, filepath.Join(dir, "SKILL.md"))
	disktest.AssertMissing(t, filepath.Join(dir, ".gitignore"))
}

func TestBackupIfPresent_Errors(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed blocker: %v", err)
	}
	testCases := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "absent file is nothing to back up", path: filepath.Join(dir, "missing.md")},
		{name: "parent is a file", path: filepath.Join(blocker, "child.md"), wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			msg, err := backupIfPresent(testCase.path)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if msg != "" {
				t.Errorf("msg = %q, want empty", msg)
			}
		})
	}
}
