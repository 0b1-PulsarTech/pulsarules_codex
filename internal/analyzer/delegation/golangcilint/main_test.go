package golangcilint

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	os.Exit(m.Run())
}

func writeStub(t *testing.T, path, script string) {
	t.Helper()

	syscall.ForkLock.Lock()
	defer syscall.ForkLock.Unlock()
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatalf("write stub: %v", err)
	}
}

func withoutVXC() Selection {
	return Selection{VXCPath: "/nonexistent/vxc"}
}

type recordedCall struct {
	dir    string
	args   string
	config string
}

func vxcWorkspace(t *testing.T, config string) string {
	t.Helper()

	project := t.TempDir()
	for _, module := range []string{"one", "two"} {
		if err := os.MkdirAll(filepath.Join(project, module), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"go.work":       "go 1.27\n\nuse (\n ./one\n ./two\n)\n",
		".golangci.yml": config,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(project, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func vxcStub(t *testing.T, record string, exitCode string) string {
	t.Helper()

	stub := filepath.Join(t.TempDir(), "vxc")
	writeStub(t, stub, "#!/bin/sh\n"+
		"printf '%s|%s\\n' \"$(pwd)\" \"$*\" >> '"+record+"'\n"+
		"printf '[{\"file\":\"x.go\",\"line\":2,\"rule\":\"errcheck\",\"message\":\"m\"}]\\n'\n"+
		"exit "+exitCode+"\n")
	return stub
}

func recordedCalls(t *testing.T, record string) []recordedCall {
	t.Helper()

	content, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	var calls []recordedCall
	for line := range strings.Lines(strings.TrimSpace(string(content))) {
		dir, args, _ := strings.Cut(strings.TrimSpace(line), "|")
		fields := strings.Fields(args)
		config := fields[len(fields)-2]
		fields[len(fields)-2] = "<copy>"
		calls = append(
			calls,
			recordedCall{dir: dir, args: strings.Join(fields, " "), config: config},
		)
	}
	return calls
}
