package trust

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestStore_Load(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		isDir   bool
		want    int
		wantErr string
	}{
		{name: "no file", want: 0},
		{name: "a valid record", content: `{"version":1,"repos":{"/r":["d"]}}`, want: 1},
		{name: "broken json", content: `{"version":`, wantErr: "bad"},
		{name: "another version", content: `{"version":2,"repos":{}}`, wantErr: "bad"},
		{name: "a dir in the way", isDir: true, wantErr: "read"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store := NewStore(t.TempDir())
			if testCase.content != "" {
				writeRecord(t, store, testCase.content)
			}
			if testCase.isDir {
				if err := os.Mkdir(store.Path(), 0o700); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
			}
			records, err := store.Load()
			gotErr := ""
			switch {
			case errors.Is(err, ErrBadStore):
				gotErr = "bad"
			case err != nil:
				gotErr = "read"
			}
			if gotErr != testCase.wantErr {
				t.Fatalf("err = %v (%q), want %q", err, gotErr, testCase.wantErr)
			}
			if len(records) != testCase.want {
				t.Fatalf("records = %v, want %d repos", records, testCase.want)
			}
		})
	}
}

func writeRecord(t *testing.T, store Store, content string) {
	t.Helper()
	if err := os.WriteFile(store.Path(), []byte(content), 0o600); err != nil {
		t.Fatalf("write record: %v", err)
	}
}

func TestStore_WithoutConfigDir(t *testing.T) {
	t.Parallel()

	store := NewStore("")
	if records, err := store.Load(); err != nil || len(records) != 0 {
		t.Fatalf("load = %v, %v; want empty, nil", records, err)
	}
	if err := store.Grant("/r", "d"); !errors.Is(err, ErrNoConfigDir) {
		t.Fatalf("grant err = %v, want %v", err, ErrNoConfigDir)
	}
}

func TestStore_Grant(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "nested", "pulsarules")
	store := NewStore(dir)
	for idx := range maxGrantsPerID + 2 {
		if err := store.Grant("/r", Digest(fmt.Sprint(idx))); err != nil {
			t.Fatalf("grant %d: %v", idx, err)
		}
	}
	if err := store.Grant("/other", "x"); err != nil {
		t.Fatalf("grant other: %v", err)
	}
	records, err := store.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	newest := Digest(fmt.Sprint(maxGrantsPerID + 1))
	got := struct{ count, other int }{len(records["/r"]), len(records["/other"])}
	want := struct{ count, other int }{maxGrantsPerID, 1}
	if got != want || records.Holds("/r", "0") || !records.Holds("/r", newest) {
		t.Fatalf("records = %v, want the newest %d grants and one other", records, maxGrantsPerID)
	}
	stat, err := os.Stat(store.Path())
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if mode := stat.Mode().Perm(); mode != 0o600 {
		t.Fatalf("mode = %v, want 0600", mode)
	}
}

func TestStore_GrantReplacesABadRecord(t *testing.T) {
	t.Parallel()

	store := NewStore(t.TempDir())
	writeRecord(t, store, "not json")
	if err := store.Grant("/r", "d"); err != nil {
		t.Fatalf("grant: %v", err)
	}
	records, err := store.Load()
	if err != nil || !records.Holds("/r", "d") {
		t.Fatalf("records = %v, %v; want the grant", records, err)
	}
}

func TestStore_GrantKeepsACopyOfABadRecord(t *testing.T) {
	t.Parallel()

	store := NewStore(t.TempDir())
	writeRecord(t, store, "not json")
	if err := store.Grant("/r", "d"); err != nil {
		t.Fatalf("grant: %v", err)
	}
	backup, err := os.ReadFile(store.Path() + ".bak")
	if err != nil || string(backup) != "not json" {
		t.Fatalf("backup = %q, %v; want the bad record kept", backup, err)
	}
}
