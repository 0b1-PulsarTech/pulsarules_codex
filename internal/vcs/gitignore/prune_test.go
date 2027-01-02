package gitignore

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
)

func TestPrune(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		rawSeed     string
		seedEntries []string
		entries     []string
		wantContent string
		wantAbsent  bool
	}{
		{
			name: "drops one entry and keeps the marker", seedEntries: []string{"a", "b"},
			entries: []string{"a"}, wantContent: markerLine + "\nb\n",
		},
		{
			name: "deletes the file once only the marker is left", seedEntries: []string{"a"},
			entries: []string{"a"}, wantAbsent: true,
		},
		{
			name: "no-op when no entry matches", seedEntries: []string{"a"},
			entries: []string{"z"}, wantContent: markerLine + "\na\n",
		},
		{
			name: "keeps a user line above the marker", rawSeed: "a\n" + markerLine + "\na\nb\n",
			entries: []string{"a"}, wantContent: "a\n" + markerLine + "\nb\n",
		},
		{
			name: "matches lines that end in CRLF", rawSeed: markerLine + "\r\na\r\n",
			entries: []string{"a"}, wantAbsent: true,
		},
		{
			name: "no-op on a hand-authored file", rawSeed: "a\nb\n",
			entries: []string{"a"}, wantContent: "a\nb\n",
		},
		{name: "no-op when absent", entries: []string{"a"}, wantAbsent: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "target")
			seedGitignore(t, dir, testCase.rawSeed, testCase.seedEntries)
			if err := Prune(dir, testCase.entries...); err != nil {
				t.Fatalf("Prune: %v", err)
			}
			path := filepath.Join(dir, ".gitignore")
			if testCase.wantAbsent {
				if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("stat err = %v, want not exist", err)
				}
				return
			}
			if got := disktest.ReadFile(t, path); got != testCase.wantContent {
				t.Errorf("content = %q, want %q", got, testCase.wantContent)
			}
		})
	}
}

func TestPrune_ReadFailure(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".gitignore"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := Prune(dir, "a"); err == nil {
		t.Error("Prune must report an unreadable .gitignore")
	}
}

func TestEntries(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		rawSeed     string
		seedEntries []string
		want        []string
	}{
		{
			name:        "marked file lists its entries",
			seedEntries: []string{"a", "b"},
			want:        []string{"a", "b"},
		},
		{
			name:    "marked file with a user comment",
			rawSeed: markerLine + "\n# mine\n\na\n",
			want:    []string{"a"},
		},
		{name: "hand-authored file lists nothing", rawSeed: "a\n"},
		{name: "absent file lists nothing"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "target")
			seedGitignore(t, dir, testCase.rawSeed, testCase.seedEntries)
			got, err := Entries(dir)
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Errorf("Entries = %v, %v, want %v", got, err, testCase.want)
			}
		})
	}
}

func TestEntries_ReadFailure(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".gitignore"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	got, err := Entries(dir)
	if err == nil {
		t.Error("Entries must report an unreadable .gitignore")
	}
	if got != nil {
		t.Errorf("Entries = %#v beside an error, want nil", got)
	}
}
