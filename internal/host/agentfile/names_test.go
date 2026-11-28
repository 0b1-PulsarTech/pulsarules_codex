package agentfile

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

func TestInstall_WarnsAboutStaleOwnedAgents(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	var seedRep report.Report
	if err := Install(
		request(t, "scout", "reviewer"),
		Dest{subagent.HostClaude, dir}, &seedRep,
	); err != nil {
		t.Fatalf("seed: %v", err)
	}
	seedFile(t, filepath.Join(dir, "mine.md"), "not ours\n")
	var rep report.Report
	if err := Install(
		request(t, "scout"), Dest{subagent.HostClaude, dir}, &rep,
	); err != nil {
		t.Fatalf("install: %v", err)
	}
	assertNote(
		t,
		rep.Warnings,
		filepath.Join(dir, "reviewer.md")+" is owned by pulsarules but not in this selection",
	)
	if strings.Contains(strings.Join(rep.Warnings, "\n"), "mine.md") {
		t.Errorf("a foreign file was reported stale: %v", rep.Warnings)
	}
}

func TestInstall_MarkerMentionIsNotStale(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	seedFile(t, filepath.Join(dir, "reviewer.md"), mentionBody)
	var rep report.Report
	if err := Install(request(t, "scout"), Dest{subagent.HostClaude, dir}, &rep); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if strings.Contains(strings.Join(rep.Warnings, "\n"), "reviewer.md") {
		t.Errorf("a user file was reported stale: %v", rep.Warnings)
	}
}

func TestInstall_EmptySelectionWarnsAboutStaleAgents(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "agents")
	var seedRep report.Report
	if err := Install(
		request(t, "scout", "reviewer"), Dest{subagent.HostClaude, dir}, &seedRep,
	); err != nil {
		t.Fatalf("seed: %v", err)
	}
	var rep report.Report
	if err := Install(request(t), Dest{subagent.HostClaude, dir}, &rep); err != nil {
		t.Fatalf("Install: %v", err)
	}
	for _, name := range []string{"scout.md", "reviewer.md"} {
		assertNote(t, rep.Warnings, filepath.Join(dir, name)+" is owned by pulsarules")
		assertPresent(t, filepath.Join(dir, name))
	}
}

func TestKnownNames(t *testing.T) {
	t.Parallel()

	if got := knownNames(nil); len(got) != 0 {
		t.Errorf("knownNames(nil) = %v, want none", got)
	}
	got := knownNames(request(t).Index)
	for _, want := range []string{"scout.md", "scout.toml", "reviewer.md", "reviewer.toml"} {
		if !slices.Contains(got, want) {
			t.Errorf("knownNames lacks %q", want)
		}
	}
	if slices.Contains(got, "mine.md") {
		t.Error("knownNames lists a name no index defines")
	}
}
