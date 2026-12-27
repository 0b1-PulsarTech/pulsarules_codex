package agentfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestInstall_GlobalWritesNoGitignore(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	req := request(t, "scout")
	req.Global = true
	var rep report.Report
	if err := Install(req, Dest{subagent.HostClaude, dir}, &rep); err != nil {
		t.Fatalf("Install: %v", err)
	}
	assertPresent(t, filepath.Join(dir, "scout.md"))
	disktest.AssertMissing(t, filepath.Join(dir, ".gitignore"))
}

func TestInstall_DropsGitignoreEntriesOfFilesItDoesNotOwn(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		mutate func(t *testing.T, dir string)
	}{
		{"user replaced our file", func(t *testing.T, dir string) {
			t.Helper()
			seedFile(t, filepath.Join(dir, "reviewer.toml"), "name = \"reviewer\"\n")
		}},
		{"user file now claims the name", func(t *testing.T, dir string) {
			t.Helper()
			if err := os.Remove(filepath.Join(dir, "reviewer.toml")); err != nil {
				t.Fatalf("remove: %v", err)
			}
			seedFile(t, filepath.Join(dir, "mine.toml"), "name = \"reviewer\"\n")
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "agents")
			req := request(t, "scout", "reviewer")
			var seedRep report.Report
			if err := Install(req, Dest{subagent.HostCodex, dir}, &seedRep); err != nil {
				t.Fatalf("seed: %v", err)
			}
			testCase.mutate(t, dir)
			var rep report.Report
			if err := Install(req, Dest{subagent.HostCodex, dir}, &rep); err != nil {
				t.Fatalf("Install: %v", err)
			}
			got := disktest.ReadFile(t, filepath.Join(dir, ".gitignore"))
			if strings.Contains(got, "reviewer.toml") {
				t.Errorf(".gitignore still ignores the user's agent: %q", got)
			}
			if !strings.Contains(got, ownedfile.Marker) || !strings.Contains(got, "scout.toml") {
				t.Errorf(".gitignore lost our own entries: %q", got)
			}
		})
	}
}

func TestInstall_KeepsAnIgnoreEntryForAnOwnedFileItSkips(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	req := request(t, "scout")
	var seedRep report.Report
	if err := Install(req, Dest{subagent.HostCodex, dir}, &seedRep); err != nil {
		t.Fatalf("seed: %v", err)
	}
	seedFile(t, filepath.Join(dir, "mine.toml"), "name = \"scout\"\n")
	var rep report.Report
	if err := Install(req, Dest{subagent.HostCodex, dir}, &rep); err != nil {
		t.Fatalf("Install: %v", err)
	}
	got := disktest.ReadFile(t, filepath.Join(dir, ".gitignore"))
	if !strings.Contains(got, "scout.toml") {
		t.Errorf("our own scout.toml is no longer ignored: %q", got)
	}
}

func TestInstall_PartialFailureStillIgnoresWrittenFiles(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	if err := os.MkdirAll(filepath.Join(dir, "reviewer.toml"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	var rep report.Report
	err := Install(request(t, "scout", "reviewer"), Dest{subagent.HostCodex, dir}, &rep)
	if err == nil {
		t.Fatal("expected the unreadable reviewer.toml to fail the install")
	}
	assertPresent(t, filepath.Join(dir, "scout.toml"))
	got := disktest.ReadFile(t, filepath.Join(dir, ".gitignore"))
	if !strings.Contains(got, "scout.toml") {
		t.Errorf(".gitignore = %q, want the file already written", got)
	}
}

func TestInstall_GitignoreFailure(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	if err := os.MkdirAll(filepath.Join(dir, ".gitignore"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	var rep report.Report
	if err := Install(request(t, "scout"), Dest{subagent.HostClaude, dir}, &rep); err == nil {
		t.Fatal("Install must report an unwritable .gitignore")
	}
}
