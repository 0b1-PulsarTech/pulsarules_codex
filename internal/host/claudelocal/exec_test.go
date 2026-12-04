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
	stub := "#!/bin/sh\necho \"$PWD|$HOME|$CLAUDE_CONFIG_DIR|$*\" >> " + log + "\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(stub), 0o700); err != nil {
		t.Fatalf("stub: %v", err)
	}
	t.Setenv("PATH", bin)
	project := t.TempDir()
	want, err := filepath.EvalSymlinks(project)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	client := Exec{
		Path: filepath.Join(bin, "claude"), Home: "/work/acme/home", ConfigDir: "/work/acme/cfg",
	}
	entry := Entry{Command: "gopls", Args: []string{"mcp"}, AlwaysLoad: true}
	if err = client.Add(project, "gopls", entry); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err = client.Remove(project, "gopls"); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	prefix := want + "|/work/acme/home|/work/acme/cfg|"
	wantLines := []string{
		prefix + `mcp add-json --scope local -- gopls ` +
			`{"type":"stdio","command":"gopls","args":["mcp"],"alwaysLoad":true}`,
		prefix + "mcp remove --scope local -- gopls",
	}
	if got := strings.TrimSpace(string(raw)); got != strings.Join(wantLines, "\n") {
		t.Errorf("calls = %q, want %q", got, wantLines)
	}
}
