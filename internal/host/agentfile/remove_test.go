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

func TestRemove_RemovesOnlyOwnedFiles(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), ".claude", "agents")
	var seedRep report.Report
	if err := Install(
		request(t, "scout",
			"reviewer",
		),
		Dest{subagent.HostClaude, dir},
		&seedRep,
	); err != nil {
		t.Fatalf("seed: %v", err)
	}
	foreign := filepath.Join(dir, "mine.md")
	seedFile(t, foreign, "my agent\n")

	var rep report.Report
	if err := Remove(request(t).Index, dir, &rep); err != nil {
		t.Fatalf("removeSubagents: %v", err)
	}
	disktest.AssertMissing(t, filepath.Join(dir, "scout.md"))
	disktest.AssertMissing(t, filepath.Join(dir, "reviewer.md"))
	assertPresent(t, foreign)
	disktest.AssertMissing(t, filepath.Join(dir, ".gitignore"))
	assertNote(t, rep.Notes, "removed subagent: "+filepath.Join(dir, "scout.md"))
}

func TestRemove_DropsEmptyDirAndToleratesAbsence(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	var rep report.Report
	if err := Remove(request(t).Index, dir, &rep); err != nil {
		t.Fatalf("absent dir: %v", err)
	}
	var seedRep report.Report
	if err := Install(
		request(t, "scout"), Dest{subagent.HostCodex, dir}, &seedRep,
	); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := Remove(request(t).Index, dir, &rep); err != nil {
		t.Fatalf("removeSubagents: %v", err)
	}
	disktest.AssertMissing(t, dir)
}

func TestRemove_EditedFileKeepsTheEdits(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	var seedRep report.Report
	if err := Install(
		request(t, "scout"), Dest{subagent.HostClaude, dir}, &seedRep,
	); err != nil {
		t.Fatalf("seed: %v", err)
	}
	path := filepath.Join(dir, "scout.md")
	seedFile(t, path, disktest.ReadFile(t, path)+"\nmy edit\n")
	var rep report.Report
	if err := Remove(request(t).Index, dir, &rep); err != nil {
		t.Fatalf("removeSubagents: %v", err)
	}
	assertNote(t, rep.Warnings, "kept your edits of "+path)
	assertNote(t, rep.Notes, "restored your edited subagent: "+path)
	if strings.Contains(strings.Join(rep.Notes, "\n"), "removed subagent") {
		t.Errorf("notes = %v, an edited file is not reported as removed", rep.Notes)
	}
	if !strings.Contains(disktest.ReadFile(t, path), "my edit") {
		t.Errorf("the user's edit was lost")
	}
}

func TestRemove_NeverTouchesFilesThatOnlyMentionTheMarker(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		file string
		seed string
	}{
		{"mention under another name", "mine.md", mentionBody},
		{"mention under one of our names", "scout.md", mentionBody},
		{"marker without hash", "scout.md", unhashedBody},
		{"marker with a wrong hash", "scout.md", badHashBody},
		{"toml mention", "scout.toml", codexMention},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "agents")
			var seedRep report.Report
			if err := Install(
				request(t, "reviewer"), Dest{subagent.HostClaude, dir}, &seedRep,
			); err != nil {
				t.Fatalf("seed: %v", err)
			}
			path := filepath.Join(dir, testCase.file)
			seedFile(t, path, testCase.seed)
			var rep report.Report
			if err := Remove(request(t).Index, dir, &rep); err != nil {
				t.Fatalf("Remove: %v", err)
			}
			if got := disktest.ReadFile(t, path); got != testCase.seed {
				t.Errorf("user file changed: %q", got)
			}
			disktest.AssertMissing(t, filepath.Join(dir, "reviewer.md"))
			disktest.AssertMissing(t, path+ownedfile.BackupSuffix)
		})
	}
}

func TestRemove_OnlyConsidersNamesWeCouldHaveWritten(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	stamped := string(ownedfile.Stamp([]byte("---\nname: my-reviewer\n---\n<!-- " +
		ownedfile.Marker + "; x -->\nbody\n")))
	renamed := filepath.Join(dir, "my-reviewer.md")
	seedFile(t, renamed, stamped)
	var rep report.Report
	if err := Remove(request(t).Index, dir, &rep); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if got := disktest.ReadFile(t, renamed); got != stamped {
		t.Errorf("a renamed file was touched: %q", got)
	}
}

func TestRemove_DropsEveryAgentNameFromOurGitignore(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	var seedRep report.Report
	if err := Install(
		request(t, "scout", "reviewer"), Dest{subagent.HostCodex, dir}, &seedRep,
	); err != nil {
		t.Fatalf("seed: %v", err)
	}
	userFile := filepath.Join(dir, "reviewer.toml")
	seedFile(t, userFile, "name = \"reviewer\"\n")
	var rep report.Report
	if err := Remove(request(t).Index, dir, &rep); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	assertPresent(t, userFile)
	disktest.AssertMissing(t, filepath.Join(dir, "scout.toml"))
	disktest.AssertMissing(t, filepath.Join(dir, ".gitignore"))
}

func TestRemove_KeepsHandAuthoredGitignore(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	seedFile(t, filepath.Join(dir, ".gitignore"), "reviewer.md\n")
	seedFile(t, filepath.Join(dir, "reviewer.md"), "mine\n")
	var rep report.Report
	if err := Remove(request(t).Index, dir, &rep); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if got := disktest.ReadFile(t, filepath.Join(dir, ".gitignore")); got != "reviewer.md\n" {
		t.Errorf("a hand-authored .gitignore changed: %q", got)
	}
}

func TestRemove_Failures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		setup func(t *testing.T, dir string)
	}{
		{"candidate is unreadable", func(t *testing.T, dir string) {
			t.Helper()
			if err := os.MkdirAll(filepath.Join(dir, "scout.md"), 0o750); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
		}},
		{"gitignore is unreadable", func(t *testing.T, dir string) {
			t.Helper()
			if err := os.MkdirAll(filepath.Join(dir, ".gitignore"), 0o750); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join(t.TempDir(), "agents")
			testCase.setup(t, dir)
			var rep report.Report
			if err := Remove(request(t).Index, dir, &rep); err == nil {
				t.Error("Remove must report the failure")
			}
		})
	}
}

func TestRemove_EmptyDirFailure(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	parent := t.TempDir()
	dir := filepath.Join(parent, "agents")
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	var rep report.Report
	if err := Remove(request(t).Index, dir, &rep); err == nil {
		t.Error("Remove must report an agents dir it cannot delete")
	}
}

func TestIsAgentFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		file string
		want bool
	}{
		{"markdown", "a.md", true},
		{"toml", "a.toml", true},
		{"gitignore", ".gitignore", false},
		{"text", "a.txt", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isAgentFile(testCase.file); got != testCase.want {
				t.Errorf("isAgentFile(%q) = %v, want %v", testCase.file, got, testCase.want)
			}
		})
	}
}
