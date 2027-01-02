package gitexclude

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

const (
	backupName   = "AGENTS.md.pulsarules-backup"
	numberedName = "AGENTS.md.pulsarules-backup.12"
	datedName    = "AGENTS.md.pulsarules-backup.2024-notas"
)

func untracked(t *testing.T, dir string) []string {
	t.Helper()

	var names []string
	for line := range strings.SplitSeq(vcstest.Git(t, dir, "status", "--porcelain", "-uall"), "\n") {
		if name, found := strings.CutPrefix(line, "?? "); found {
			names = append(names, name)
		}
	}
	return names
}

func writeNames(t *testing.T, dir string, names ...string) {
	t.Helper()

	for _, name := range names {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAdd_ExcludesOurBackupCopies(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		isTracked bool
		want      []string
	}{
		{
			name: "copies of a file we exclude are hidden",
			want: []string{
				"AGENTS.md.pulsarules-backup-mine", datedName, "docs/notes.md.pulsarules-backup",
			},
		},
		{
			name:      "copies of a versioned file stay visible",
			isTracked: true,
			want: []string{
				backupName, "AGENTS.md.pulsarules-backup-mine", numberedName, datedName,
				"docs/notes.md.pulsarules-backup",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir, _ := initRepo(t)
			writeNames(t, dir, "AGENTS.md")
			if testCase.isTracked {
				vcstest.Git(t, dir, "add", "-f", "AGENTS.md")
			}
			if _, err := Add(dir, Plan{Targets: []string{"claude"}}); err != nil {
				t.Fatalf("Add: %v", err)
			}
			writeNames(
				t, dir, backupName, "AGENTS.md.pulsarules-backup-mine", numberedName,
				"docs/notes.md.pulsarules-backup", datedName,
			)
			if got := untracked(t, dir); !slices.Equal(got, testCase.want) {
				t.Errorf("untracked = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAdd_DropsTheCopyLinesOnceTheFileIsVersioned(t *testing.T) {
	t.Parallel()

	dir, exclude := initRepo(t)
	plan := Plan{Targets: []string{"claude"}}
	if _, err := Add(dir, plan); err != nil {
		t.Fatalf("Add: %v", err)
	}
	writeNames(t, dir, "AGENTS.md")
	vcstest.Git(t, dir, "add", "-f", "AGENTS.md")
	if _, err := Add(dir, plan); err != nil {
		t.Fatalf("second Add: %v", err)
	}
	if got := readExclude(t, exclude); strings.Contains(got, backupName) {
		t.Errorf("exclude still hides the copies of a versioned file:\n%s", got)
	}
}

func TestRemove_DropsTheCopyLinesWithTheirFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		disk []string
		want bool
	}{
		{name: "the file stays", disk: []string{"AGENTS.md"}, want: true},
		{name: "the file is gone, its copy left behind", disk: []string{backupName}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir, exclude := initRepo(t)
			if _, err := Add(dir, Plan{Targets: []string{"claude"}}); err != nil {
				t.Fatalf("Add: %v", err)
			}
			writeNames(t, dir, testCase.disk...)
			if _, err := Remove(dir); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			got := readExclude(t, exclude)
			for _, line := range []string{"/" + backupName, "/" + backupName + ".[0-9]*"} {
				if strings.Contains(got, line+"\n") != testCase.want {
					t.Errorf(
						"line %q present = %v, want %v:\n%s",
						line,
						!testCase.want,
						testCase.want,
						got,
					)
				}
			}
		})
	}
}
