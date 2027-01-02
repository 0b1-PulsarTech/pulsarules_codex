package host

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestAgentsTargetName(t *testing.T) {
	t.Parallel()
	if got := (agentsTarget{}).Name(); got != "agents" {
		t.Fatalf("Name() = %q, want agents", got)
	}
}

func TestAgentsTargetPresent(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		makeAgents bool
		want       bool
	}{
		{name: "AGENTS.md present", makeAgents: true, want: true},
		{name: "untouched project", want: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			if testCase.makeAgents {
				path := filepath.Join(base, "AGENTS.md")
				if err := os.WriteFile(path, []byte("# AGENTS.md\n"), 0o600); err != nil {
					t.Fatalf("seed AGENTS.md: %v", err)
				}
			}
			if got := (agentsTarget{}).Present(base); got != testCase.want {
				t.Errorf("Present(%q) = %v, want %v", base, got, testCase.want)
			}
		})
	}
}

func TestAgentsTargetPresent_DefersToTheTargetsThatShareAgentsMD(t *testing.T) {
	t.Parallel()

	for _, dir := range []string{".opencode", ".codex"} {
		t.Run(dir, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			agentsPath := filepath.Join(base, "AGENTS.md")
			if err := os.WriteFile(agentsPath, []byte("# AGENTS.md\n"), 0o600); err != nil {
				t.Fatalf("seed AGENTS.md: %v", err)
			}
			if err := os.MkdirAll(filepath.Join(base, dir), 0o750); err != nil {
				t.Fatalf("mkdir %s: %v", dir, err)
			}
			if got := (agentsTarget{}).Present(base); got {
				t.Errorf("Present() = true, want false (the %s target owns this AGENTS.md)", dir)
			}
		})
	}
}

func TestAgentsTargetInstall(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})

	report, err := agentsTarget{}.Install(ctx)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}

	agentsDoc := filepath.Join(base, "AGENTS.md")
	if _, statErr := os.Stat(agentsDoc); statErr != nil {
		t.Errorf("missing %q: %v", agentsDoc, statErr)
	}
	if _, statErr := os.Stat(filepath.Join(base, ".claude")); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("agents target should not write .claude, stat err = %v", statErr)
	}
	if len(report.Notes) == 0 {
		t.Error("expected a note recording the write")
	}
}

func TestAgentsTargetUninstall(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	if _, err := (agentsTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	agentsDoc := filepath.Join(base, "AGENTS.md")
	if _, statErr := os.Stat(agentsDoc); statErr != nil {
		t.Fatalf("Install did not write %q: %v", agentsDoc, statErr)
	}

	uctx := UninstallContext{Base: base}
	if _, err := (agentsTarget{}).Uninstall(uctx); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, statErr := os.Stat(agentsDoc); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("expected %q to be removed, stat err = %v", agentsDoc, statErr)
	}

	if _, err := (agentsTarget{}).Uninstall(uctx); err != nil {
		t.Fatalf("second Uninstall: %v", err)
	}
}

func TestAgentsUninstall_KeepSkills(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	if _, err := (agentsTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	agentsDoc := filepath.Join(base, "AGENTS.md")

	uctx := UninstallContext{Base: base, KeepSkills: true}
	if _, err := (agentsTarget{}).Uninstall(uctx); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, statErr := os.Stat(agentsDoc); statErr != nil {
		t.Errorf("--keep-skills should have kept %q, stat err = %v", agentsDoc, statErr)
	}
}

func TestAgentsUninstall_UserAuthored(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	agentsDoc := filepath.Join(base, "AGENTS.md")
	foreign := "# My own AGENTS.md\nDo not touch.\n"
	if err := os.WriteFile(agentsDoc, []byte(foreign), 0o600); err != nil {
		t.Fatalf("seed user-authored AGENTS.md: %v", err)
	}

	uctx := UninstallContext{Base: base}
	if _, err := (agentsTarget{}).Uninstall(uctx); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	got, err := os.ReadFile(agentsDoc) //nolint:gosec // test fixture.
	if err != nil {
		t.Fatalf("expected user-authored AGENTS.md to survive, read err = %v", err)
	}
	if string(got) != foreign {
		t.Errorf("AGENTS.md content changed, got %q want %q", got, foreign)
	}
}

func TestAgentsInstall_UserAuthoredRoundTrip(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	agentsDoc := filepath.Join(base, "AGENTS.md")
	foreign := "# My own AGENTS.md\nDo not touch, it predates pulsarules_cli.\n"
	if err := os.WriteFile(agentsDoc, []byte(foreign), 0o600); err != nil {
		t.Fatalf("seed user-authored AGENTS.md: %v", err)
	}

	ctx := newTestContext(t, base, []string{"go-style"})
	report, err := (agentsTarget{}).Install(ctx)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if len(report.Warnings) == 0 {
		t.Error("expected a warning that the foreign AGENTS.md was kept, not overwritten")
	}
	got, readErr := os.ReadFile(agentsDoc) //nolint:gosec // test fixture.
	if readErr != nil || string(got) != foreign {
		t.Fatalf(
			"Install changed a foreign AGENTS.md: err=%v got=%q want=%q",
			readErr,
			got,
			foreign,
		)
	}

	uctx := UninstallContext{Base: base}
	if _, err = (agentsTarget{}).Uninstall(uctx); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	got, readErr = os.ReadFile(agentsDoc) //nolint:gosec // test fixture.
	if readErr != nil {
		t.Fatalf("expected user-authored AGENTS.md to survive the full round trip: %v", readErr)
	}
	if string(got) != foreign {
		t.Errorf("AGENTS.md content changed, got %q want %q", got, foreign)
	}
}

func TestAGENTSMD_EditsSurviveReinstallAndUninstall(t *testing.T) {
	t.Parallel()

	for _, target := range []Target{agentsTarget{}, opencodeTarget{}, codexTarget{}} {
		t.Run(target.Name(), func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			path := filepath.Join(base, "AGENTS.md")
			ctx := newTestContext(t, base, []string{"go-style"})
			if _, err := target.Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			const notes = "\nMy own team rules.\n"
			appendToFile(t, path, notes)
			reinstalled, err := target.Install(ctx)
			if err != nil || len(reinstalled.Warnings) != 1 {
				t.Fatalf("reinstall = %v, %q, want one backup warning", err, reinstalled.Warnings)
			}
			assertFileEnds(t, path+".pulsarules-backup", notes)
			if err = os.Remove(path + ".pulsarules-backup"); err != nil {
				t.Fatal(err)
			}
			appendToFile(t, path, notes)
			removed, err := target.Uninstall(UninstallContext{Base: base})
			if err != nil || len(removed.Warnings) != 1 {
				t.Fatalf("uninstall = %v, %q, want one backup warning", err, removed.Warnings)
			}
			assertFileEnds(t, path+".pulsarules-backup", notes)
		})
	}
}

func TestAGENTSMD_ProjectTextSurvivesReinstalls(t *testing.T) {
	t.Parallel()

	const mine = "A desktop app in Rust.\r\n"
	testCases := []struct {
		name    string
		targets []Target
	}{
		{name: "agents", targets: []Target{agentsTarget{}, agentsTarget{}, agentsTarget{}}},
		{name: "opencode", targets: []Target{opencodeTarget{}, opencodeTarget{}}},
		{name: "codex", targets: []Target{codexTarget{}, codexTarget{}}},
		{name: "in turns", targets: []Target{opencodeTarget{}, codexTarget{}, agentsTarget{}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			path := filepath.Join(base, "AGENTS.md")
			ctx := newTestContext(t, base, []string{"go-style"})
			if _, err := (agentsTarget{}).Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			const marker = "<!-- pulsarules:project end -->"
			body := strings.Replace(readText(t, path), marker, mine+marker, 1)
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatalf("edit section: %v", err)
			}
			for _, target := range testCase.targets {
				if _, err := target.Install(ctx); err != nil {
					t.Fatalf("Install: %v", err)
				}
			}
			if got := readText(t, path); !strings.Contains(got, mine+marker) {
				t.Errorf("project section lost %q:\n%s", mine, got)
			}
			disktest.AssertMissing(t, path+ownedfile.BackupSuffix)
		})
	}
}

func TestAGENTSMD_NeutralProjectHasNoGoText(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"commits"})
	ctx.NeutralOnly = true
	if _, err := (agentsTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	got := readText(t, filepath.Join(base, "AGENTS.md"))
	for _, word := range []string{
		"Go service", "go test", "golangci", "gofumpt", "Effective Go", "init()", "fmt.Errorf",
		"panic", "Taskfile",
	} {
		if strings.Contains(got, word) {
			t.Errorf("neutral AGENTS.md carries %q", word)
		}
	}
}

func TestAGENTSMD_WorktreeLinkLeavesTheMainFileAlone(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	main, linked := filepath.Join(root, "crab"), filepath.Join(root, "feature_x")
	if err := os.Mkdir(main, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	vcstest.Init(t, main)
	vcstest.Git(t, main, "commit", "--quiet", "--allow-empty", "-m", "x")
	vcstest.Git(t, main, "worktree", "add", "--quiet", linked)
	if _, err := (agentsTarget{}).Install(
		newTestContext(t, main, []string{"go-style"}),
	); err != nil {
		t.Fatalf("Install: %v", err)
	}
	mainFile, link := filepath.Join(main, "AGENTS.md"), filepath.Join(linked, "AGENTS.md")
	appendToFile(t, mainFile, "\nmine\n")
	want := readText(t, mainFile)
	if err := os.Symlink(mainFile, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	ctx := newTestContext(t, linked, []string{"go-style", "commits"})
	installed, err := (agentsTarget{}).Install(ctx)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	removed, err := (agentsTarget{}).Uninstall(UninstallContext{Base: linked})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	for _, notes := range [][]string{installed.Notes, removed.Notes} {
		if !strings.Contains(strings.Join(notes, "\n"), "AGENTS.md links to ") {
			t.Errorf("notes = %q, want the link named", notes)
		}
	}
	if got := readText(t, mainFile); got != want {
		t.Errorf("main AGENTS.md changed:\n%s", got)
	}
	if got, linkErr := os.Readlink(link); linkErr != nil || got != mainFile {
		t.Errorf("Readlink = %q, %v, want %q", got, linkErr, mainFile)
	}
	disktest.AssertMissing(t, mainFile+ownedfile.BackupSuffix)
}

func readText(tb testing.TB, path string) string {
	tb.Helper()
	body, err := os.ReadFile(path) //nolint:gosec // test fixture.
	if err != nil {
		tb.Fatal(err)
	}
	return string(body)
}

func appendToFile(tb testing.TB, path, text string) {
	tb.Helper()
	body, err := os.ReadFile(path) //nolint:gosec // test fixture.
	if err != nil {
		tb.Fatal(err)
	}
	if err = os.WriteFile(path, append(body, text...), 0o600); err != nil {
		tb.Fatal(err)
	}
}

func assertFileEnds(tb testing.TB, path, suffix string) {
	tb.Helper()
	got, err := os.ReadFile(path) //nolint:gosec // test fixture.
	if err != nil || !strings.HasSuffix(string(got), suffix) {
		tb.Errorf("%s = %q, %v, want it to end with %q", path, got, err, suffix)
	}
}

func TestAgentsInstall_NotesUnsupportedSubagents(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ids  []string
		want bool
	}{
		{"subagents requested", []string{"scout"}, true},
		{"none requested", nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			report, err := agentsTarget{}.Install(subagentContext(t, base, testCase.ids...))
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			got := strings.Contains(
				strings.Join(report.Notes, "\n"), "subagents: not supported by target agents",
			)
			if got != testCase.want {
				t.Errorf("note present = %v, want %v (%v)", got, testCase.want, report.Notes)
			}
			disktest.AssertMissing(t, filepath.Join(base, ".claude"))
		})
	}
}
