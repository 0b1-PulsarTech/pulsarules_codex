package claudelocal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExec_RunsClaudeMCPInTheProject(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(bin, "calls.log")
	stub := "#!/bin/sh\necho \"$PWD|$*\" >> " + log + "\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(stub), 0o700); err != nil {
		t.Fatalf("stub: %v", err)
	}
	t.Setenv("PATH", bin)
	project := t.TempDir()
	want, err := filepath.EvalSymlinks(project)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	if !Installed() {
		t.Fatal("Installed = false with a claude on PATH")
	}
	entry := Entry{Command: "gopls", Args: []string{"mcp"}, AlwaysLoad: true}
	if err = (Exec{}).Add(project, "gopls", entry); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err = (Exec{}).Remove(project, "gopls"); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	wantLines := []string{
		want + `|mcp add-json --scope local -- gopls ` +
			`{"type":"stdio","command":"gopls","args":["mcp"],"alwaysLoad":true}`,
		want + "|mcp remove --scope local -- gopls",
	}
	if strings.Join(lines, "\n") != strings.Join(wantLines, "\n") {
		t.Errorf("calls = %q, want %q", lines, wantLines)
	}
}
