//go:build unix

package nolint

import (
	"maps"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestDartOff_FIFO(t *testing.T) {
	t.Parallel()

	const (
		deadline = 10 * time.Second
		off      = "linter:\n  rules:\n    avoid_print: false\n"
	)
	testCases := []struct {
		name, pipe, include string
	}{
		{"included file is a pipe", "pipe.yaml", "include: pipe.yaml\n"},
		{
			"package map is a pipe",
			".dart_tool/package_config.json", "include: package:team/strict.yaml\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, ".dart_tool", "keep"), "")
			if err := syscall.Mkfifo(filepath.Join(dir, testCase.pipe), 0o600); err != nil {
				t.Fatalf("mkfifo: %v", err)
			}
			done := make(chan map[string]bool, 1)
			go func() {
				raw := []byte(testCase.include + off)
				done <- dartOff(dir, "analysis_options.yaml", raw)
			}()
			select {
			case got := <-done:
				want := map[string]bool{"avoid_print": true}
				if !maps.Equal(got, want) {
					t.Errorf("dartOff() = %v, want %v", got, want)
				}
			case <-time.After(deadline):
				t.Fatal("reading a pipe blocked")
			}
		})
	}
}
