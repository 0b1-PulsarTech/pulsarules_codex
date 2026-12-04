package claudelocal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestExec_GivesUpOnAHungClaude(t *testing.T) {
	t.Parallel()

	bin := t.TempDir()
	stub := "#!/bin/sh\nexec sleep 5\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(stub), 0o700); err != nil {
		t.Fatalf("stub: %v", err)
	}
	client := Exec{Path: filepath.Join(bin, "claude"), Timeout: 200 * time.Millisecond}

	err := client.Remove(t.TempDir(), "gopls")

	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("Remove = %v, want a timed out error", err)
	}
}

func TestExec_AddsAnHTTPEntryWithItsURLAndHeaders(t *testing.T) {
	t.Parallel()

	bin := t.TempDir()
	log := filepath.Join(bin, "calls.log")
	stub := "#!/bin/sh\necho \"$*\" >> " + log + "\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(stub), 0o700); err != nil {
		t.Fatalf("stub: %v", err)
	}
	client := Exec{Path: filepath.Join(bin, "claude")}
	entry := Entry{
		Type: "http", URL: "${ACME_URL}/mcp",
		Headers: map[string]string{"Authorization": "Bearer ${ACME_TOKEN}"},
	}

	if err := client.Add(t.TempDir(), "tracker", entry); err != nil {
		t.Fatalf("Add: %v", err)
	}

	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	want := `mcp add-json --scope local -- tracker ` +
		`{"type":"http","url":"${ACME_URL}/mcp","headers":{"Authorization":"Bearer ${ACME_TOKEN}"}}`
	if got := strings.TrimSpace(string(raw)); got != want {
		t.Errorf("call = %q, want %q", got, want)
	}
}

func TestExec_DoesNotWaitForAChildHoldingThePipe(t *testing.T) {
	t.Parallel()

	bin := t.TempDir()
	stub := "#!/bin/sh\nsleep 8 &\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(stub), 0o700); err != nil {
		t.Fatalf("stub: %v", err)
	}
	client := Exec{Path: filepath.Join(bin, "claude"), Timeout: time.Second}

	start := time.Now()
	err := client.Remove(t.TempDir(), "gopls")
	elapsed := time.Since(start)

	if err != nil || elapsed > 4*time.Second {
		t.Errorf("Remove = %v after %s, want nil well before the child ends", err, elapsed)
	}
}
