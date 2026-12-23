package summarycache

import (
	"log/slog"
	"testing"
)

func openTemp(tb testing.TB, limit Limit) *Store {
	tb.Helper()
	return newStore(tb.TempDir(), limit, fixedVersion("v1"), slog.New(slog.DiscardHandler))
}

func fixedVersion(version string) func() (string, error) {
	return func() (string, error) { return version, nil }
}

func mustKey(tb testing.TB, store *Store, subject Subject) string {
	tb.Helper()
	key, ok := store.Key(subject)
	if !ok {
		tb.Fatalf("Key(%+v) is not usable", subject)
	}
	return key
}

func subjectAt(path string) Subject { return Subject{Path: path} }
