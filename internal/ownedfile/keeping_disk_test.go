package ownedfile

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteKeeping_ReplacesRatherThanTruncates(t *testing.T) {
	t.Parallel()

	old := stamped("mine\n") + "extra\n"
	path := keptFile(t, old)
	other := path + ".hard"
	if err := os.Link(path, other); err != nil {
		t.Fatalf("link: %v", err)
	}
	if _, _, err := WriteKeeping(path, []byte(testPage()), testKeeping()); err != nil {
		t.Fatalf("WriteKeeping: %v", err)
	}
	if got := contentOf(t, other); got != old {
		t.Errorf("the old file was written in place: %q", got)
	}
}

func TestWriteKeeping_KeepsTheFileMode(t *testing.T) {
	t.Parallel()

	path := keptFile(t, stamped("mine\n")+"extra\n")
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, _, err := WriteKeeping(path, []byte(testPage()), testKeeping()); err != nil {
		t.Fatalf("WriteKeeping: %v", err)
	}
	for _, name := range []string{path, path + BackupSuffix} {
		stat, err := os.Stat(name)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		if got := stat.Mode().Perm(); got != fs.FileMode(0o640) {
			t.Errorf("mode of %s = %v, want 0640", name, got)
		}
	}
}

func TestWriteKeeping_Links(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		seed       string
		want       string
		wantBackup string
	}{
		{name: "writes through to the target", seed: stamped("mine\n"), want: stamped("mine\n")},
		{
			name:       "backs up a copy and keeps the link",
			seed:       stamped("mine\n") + "x\n",
			want:       stamped("mine\n"),
			wantBackup: stamped("mine\n") + "x\n",
		},
		{name: "fills a dangling link", want: stamped(testSeed)},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			target := keptFile(t, testCase.seed)
			path := filepath.Join(t.TempDir(), "AGENTS.md")
			if err := os.Symlink(target, path); err != nil {
				t.Fatalf("symlink: %v", err)
			}
			if _, _, err := WriteKeeping(path, []byte(testPage()), testKeeping()); err != nil {
				t.Fatalf("WriteKeeping: %v", err)
			}
			if got, err := os.Readlink(path); err != nil || got != target {
				t.Errorf("Readlink = %q, %v, want %q", got, err, target)
			}
			if got := contentOf(t, target); got != testCase.want {
				t.Errorf("target = %q, want %q", got, testCase.want)
			}
			if got := contentOf(t, path+BackupSuffix); got != testCase.wantBackup {
				t.Errorf("backup = %q, want %q", got, testCase.wantBackup)
			}
		})
	}
}

func TestWriteKeeping_FailedWriteKeepsTheText(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}

	testCases := []struct {
		name     string
		seed     string
		fileMode fs.FileMode
		dirMode  fs.FileMode
	}{
		{
			name:     "read only directory, nothing to back up",
			seed:     stamped("mine\n"),
			fileMode: 0o600,
			dirMode:  0o500,
		},
		{
			name:     "read only directory, backup refused",
			seed:     stamped("mine\n") + "extra\n",
			fileMode: 0o600,
			dirMode:  0o500,
		},
		{name: "unreadable file", seed: stamped("mine\n"), fileMode: 0, dirMode: 0o700},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := keptFile(t, testCase.seed)
			dir := filepath.Dir(path)
			if err := os.Chmod(path, testCase.fileMode); err != nil {
				t.Fatalf("chmod file: %v", err)
			}
			if err := os.Chmod(dir, testCase.dirMode); err != nil {
				t.Fatalf("chmod dir: %v", err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			outcome, _, err := WriteKeeping(path, []byte(testPage()), testKeeping())
			if err == nil || outcome != Kept {
				t.Fatalf("WriteKeeping = %v, %v, want Kept and an error", outcome, err)
			}
			if err = os.Chmod(path, 0o600); err != nil {
				t.Fatalf("chmod back: %v", err)
			}
			if got := contentOf(t, path); got != testCase.seed {
				t.Errorf("file = %q, want %q", got, testCase.seed)
			}
		})
	}
}

func TestKeeping_NothingChangesWhenTheBackupFails(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}

	testCases := []struct {
		name string
		run  func(path string) (Outcome, Ledger, error)
	}{
		{name: "write", run: func(path string) (Outcome, Ledger, error) {
			return WriteKeeping(path, []byte(testPage()), testKeeping())
		}},
		{name: "remove", run: func(path string) (Outcome, Ledger, error) {
			return RemoveKeeping(path, testKeeping())
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			edited := stamped("mine\n") + "extra\n"
			target := keptFile(t, edited)
			dir := t.TempDir()
			path := filepath.Join(dir, "AGENTS.md")
			if err := os.Symlink(target, path); err != nil {
				t.Fatalf("symlink: %v", err)
			}
			if err := os.Chmod(dir, 0o500); err != nil {
				t.Fatalf("chmod: %v", err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			if outcome, _, err := testCase.run(path); err == nil || outcome != Kept {
				t.Fatalf("outcome, err = %v, %v, want Kept and an error", outcome, err)
			}
			if got := contentOf(t, target); got != edited {
				t.Errorf("target = %q, want %q", got, edited)
			}
		})
	}
}
