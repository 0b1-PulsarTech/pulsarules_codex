package mcp

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeOnPath(tb testing.TB, names ...string) {
	tb.Helper()
	dir := tb.TempDir()
	for _, name := range names {
		if err := os.WriteFile(
			filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700,
		); err != nil {
			tb.Fatalf("write fake %q on PATH: %v", name, err)
		}
	}
	tb.Setenv("PATH", dir)
}
