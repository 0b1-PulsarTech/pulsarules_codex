package summarycache

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestStore_Load(t *testing.T) {
	t.Parallel()

	body := []byte(`{"Path":"a.ts"}`)
	testCases := []struct {
		name   string
		stored []byte
		wantOK bool
	}{
		{"nothing stored", nil, false},
		{"stored whole", seal(body), true},
		{"empty file", []byte{}, false},
		{"cut short", seal(body)[:40], false},
		{"one byte flipped", append(seal(body[:len(body)-1]), '!'), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store := openTemp(t, LimitDefault)
			key := mustKey(t, store, subjectAt("a.ts"))
			if testCase.stored != nil {
				seedFile(t, store.path(key), testCase.stored)
			}
			got, ok := store.Load(key)
			if ok != testCase.wantOK || (ok && !bytes.Equal(got, body)) {
				t.Fatalf("Load = %q, %v; want ok %v", got, ok, testCase.wantOK)
			}
			store.Save(key, body)
			if got, ok = store.Load(key); !ok || !bytes.Equal(got, body) {
				t.Fatalf("Load after Save = %q, %v; want %q", got, ok, body)
			}
		})
	}
}

func seedFile(tb testing.TB, path string, content []byte) {
	tb.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		tb.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		tb.Fatalf("write: %v", err)
	}
}

func TestStore_Load_RefreshesOldEntry(t *testing.T) {
	t.Parallel()

	store := openTemp(t, LimitDefault)
	key := mustKey(t, store, subjectAt("a.ts"))
	store.Save(key, []byte("body"))
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(store.path(key), old, old); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	if _, ok := store.Load(key); !ok {
		t.Fatal("Load missed a stored entry")
	}
	stat, err := os.Stat(store.path(key))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !stat.ModTime().After(old.Add(time.Hour)) {
		t.Fatalf("modified at %v, want it refreshed", stat.ModTime())
	}
}

func TestStore_Key_Unusable(t *testing.T) {
	t.Parallel()

	failing := func() (string, error) { return "", errors.New("no binary") }
	testCases := []struct {
		name  string
		store *Store
	}{
		{"no store", nil},
		{
			"unknown version",
			newStore(t.TempDir(), LimitDefault, failing, slog.New(slog.DiscardHandler)),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if key, ok := testCase.store.Key(Subject{}); ok {
				t.Fatalf("Key = %q, want none", key)
			}
		})
	}
}

func TestStore_Save_UnwritableTurnsOff(t *testing.T) {
	t.Parallel()

	blocked := filepath.Join(t.TempDir(), "file")
	seedFile(t, blocked, []byte("not a directory"))
	store := newStore(blocked, LimitDefault, fixedVersion("v1"), slog.New(slog.DiscardHandler))
	store.Save(mustKey(t, store, Subject{}), []byte("body"))
	if key, ok := store.Key(Subject{}); ok {
		t.Fatalf("Key after a failed Save = %q, want none", key)
	}
}

func TestStore_ConcurrentSave(t *testing.T) {
	t.Parallel()

	const writers = 16
	dir := t.TempDir()
	body := bytes.Repeat([]byte("summary "), 1<<13)
	start := make(chan struct{})
	var group sync.WaitGroup
	for range writers {
		store := newStore(dir, LimitDefault, fixedVersion("v1"), slog.New(slog.DiscardHandler))
		key := mustKey(t, store, subjectAt("a.ts"))
		group.Go(func() {
			<-start
			for range writers {
				store.Save(key, body)
				if got, ok := store.Load(key); !ok || !bytes.Equal(got, body) {
					t.Errorf("Load = %d bytes, %v; want %d", len(got), ok, len(body))
				}
			}
		})
	}
	close(start)
	group.Wait()
	entries, _, err := newStore(dir, LimitDefault, nil, nil).entries()
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %+v, %v; want only the published one", entries, err)
	}
}

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestOpen(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	t.Setenv("HOME", base)
	userCache, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("UserCacheDir: %v", err)
	}
	testCases := []struct {
		name    string
		limit   Limit
		wantDir string
	}{
		{"off", LimitOff, ""},
		{"on", LimitDefault, filepath.Join(userCache, "pulsarules", "summary")},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var dir string
			if store := Open(testCase.limit, slog.New(slog.DiscardHandler)); store != nil {
				dir = store.dir
			}
			if dir != testCase.wantDir {
				t.Fatalf("Open dir = %q, want %q", dir, testCase.wantDir)
			}
		})
	}
}
