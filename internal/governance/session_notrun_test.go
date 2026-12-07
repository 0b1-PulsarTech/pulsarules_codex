package governance

import (
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func binDir(t *testing.T, tools ...string) string {
	t.Helper()

	bin := t.TempDir()
	for _, name := range tools {
		syscall.ForkLock.Lock()
		err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nprintf '{}'\n"), 0o700)
		syscall.ForkLock.Unlock()
		if err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return bin
}

func notRun(t *testing.T) []finding.Unavailable {
	t.Helper()

	dir := t.TempDir()
	writeFileAtDir(t, dir, "a.go", "package x\n")
	writeFileAtDir(t, dir, "go.mod", "module example.test/acme\n\ngo 1.27\n")
	sess := NewSession(&goldenRepo{root: dir}, nil, testCatalog(t), nil)
	return sess.Analyze(Request{Scope: ScopeFull, Files: FileSetAll}).NotRun
}

func TestSession_ReportsAnalyzersThatDidNotRun(t *testing.T) {
	testCases := []struct {
		name  string
		tools []string
		want  []finding.Unavailable
	}{
		{
			name: "missing golangci-lint is reported",
			want: []finding.Unavailable{{Analyzer: "golangci-lint", Reason: "binary not found"}},
		},
		{name: "present golangci-lint is unchanged", tools: []string{"golangci-lint"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", binDir(t, testCase.tools...))
			if got := notRun(t); !slices.Equal(got, testCase.want) {
				t.Errorf("NotRun = %v, want %v", got, testCase.want)
			}
		})
	}
}
