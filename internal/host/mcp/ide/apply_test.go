package ide

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type claudeFake struct {
	missing bool
	failOn  string
	calls   []string
}

func (fake *claudeFake) Installed() bool { return !fake.missing }

func (fake *claudeFake) RemoveUser(name string) error {
	fake.calls = append(fake.calls, name)
	if name == fake.failOn {
		return errors.New("exit status 1")
	}
	return nil
}

func backupsOf(t *testing.T, path string) []string {
	t.Helper()
	found, err := filepath.Glob(path + ".pulsarules-backup-*")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestPlan_Apply(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		fake        *claudeFake
		wantCalls   []string
		wantRemoved []string
		wantFailed  []string
		wantErr     error
		wantBackups int
	}{
		{
			name: "removes every candidate", fake: &claudeFake{},
			wantCalls: []string{"goland", "vscode"}, wantRemoved: []string{"goland", "vscode"},
			wantBackups: 1,
		},
		{
			name: "claude missing changes nothing", fake: &claudeFake{missing: true},
			wantErr: ErrClaudeMissing,
		},
		{
			name: "one remove fails", fake: &claudeFake{failOn: "goland"},
			wantCalls: []string{"goland", "vscode"}, wantRemoved: []string{"vscode"},
			wantFailed: []string{"goland"}, wantErr: ErrRemove, wantBackups: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := seed(t, userFile)
			plan, err := Build(path, nil)
			if err != nil {
				t.Fatal(err)
			}
			result, err := plan.Apply(testCase.fake)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Apply() error = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(testCase.fake.calls, testCase.wantCalls) ||
				!slices.Equal(result.Removed, testCase.wantRemoved) ||
				!slices.Equal(result.Failed, testCase.wantFailed) {
				t.Errorf("calls=%v result=%+v", testCase.fake.calls, result)
			}
			checkBackups(t, path, testCase.wantBackups)
		})
	}
}

func checkBackups(t *testing.T, path string, want int) {
	t.Helper()
	saved := backupsOf(t, path)
	if len(saved) != want {
		t.Fatalf("backups = %v, want %d", saved, want)
	}
	if after, _ := os.ReadFile(path); string(after) != userFile {
		t.Error("Apply rewrote the claude json itself")
	}
	for _, name := range saved {
		body, _ := os.ReadFile(name)
		stat, _ := os.Stat(name)
		if string(body) != userFile || stat.Mode().Perm() != 0o600 {
			t.Errorf("backup body or mode wrong: %v", stat.Mode())
		}
	}
}

func TestPlan_ApplyBackupFails(t *testing.T) {
	t.Parallel()

	path := seed(t, userFile)
	plan, err := Build(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Dir(path)
	if err = os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	fake := &claudeFake{}
	_, err = plan.Apply(fake)
	if err == nil || !strings.Contains(err.Error(), "back up") {
		t.Fatalf("Apply() error = %v, want a back up error", err)
	}
	if len(fake.calls) != 0 {
		t.Errorf("claude ran after a failed backup: %v", fake.calls)
	}
}

func TestPlan_ApplyTwiceKeepsBothBackups(t *testing.T) {
	t.Parallel()

	path := seed(t, userFile)
	for range 2 {
		plan, err := Build(path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = plan.Apply(&claudeFake{}); err != nil {
			t.Fatal(err)
		}
	}
	if saved := backupsOf(t, path); len(saved) != 2 {
		t.Errorf("backups = %v, want 2 distinct files", saved)
	}
}

func TestPlan_ApplyNothing(t *testing.T) {
	t.Parallel()

	result, err := Plan{}.Apply(&claudeFake{missing: true})
	if err != nil || result.Backup != "" {
		t.Errorf("Apply() = %+v, %v, want a no-op", result, err)
	}
}

func TestPlan_ApplySkipsUnsafeNames(t *testing.T) {
	t.Parallel()

	path := seed(t, userFile)
	plan := Plan{Path: path, raw: []byte(userFile), Candidates: []Candidate{
		{Name: "goland", Reason: "x"}, {Name: "a\nb", Reason: "x"}, {Name: "$(x)", Reason: "x"},
	}}
	fake := &claudeFake{}
	result, err := plan.Apply(fake)
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if !slices.Equal(fake.calls, []string{"goland"}) {
		t.Errorf("claude calls = %q, want only goland", fake.calls)
	}
	if !slices.Equal(result.Skipped, []string{"a\nb", "$(x)"}) {
		t.Errorf("Skipped = %q", result.Skipped)
	}
}

func TestPlan_ApplyAllUnsafeMakesNoBackup(t *testing.T) {
	t.Parallel()

	path := seed(t, userFile)
	plan := Plan{Path: path, raw: []byte(userFile), Candidates: []Candidate{{Name: "a b"}}}
	fake := &claudeFake{}
	result, err := plan.Apply(fake)
	if err != nil || result.Backup != "" || len(backupsOf(t, path)) != 0 || len(fake.calls) != 0 {
		t.Errorf("Apply() = %+v, %v, want nothing run and no backup", result, err)
	}
	if !slices.Equal(result.Skipped, []string{"a b"}) {
		t.Errorf("Skipped = %q", result.Skipped)
	}
}
