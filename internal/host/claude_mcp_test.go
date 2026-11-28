package host

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestUnwireClaudeMCP_NoNoteWhenNothingChanged(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		seedMCP string
	}{
		{name: "absent .mcp.json"},
		{name: "present .mcp.json with no gopls entry", seedMCP: `{"mcpServers": {"other": {}}}`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			repoDir := t.TempDir()
			if testCase.seedMCP != "" {
				path := filepath.Join(repoDir, ".mcp.json")
				if err := os.WriteFile(path, []byte(testCase.seedMCP), 0o600); err != nil {
					t.Fatalf("seed .mcp.json: %v", err)
				}
			}

			var report Report
			if err := unwireClaudeMCP(repoDir, &report); err != nil {
				t.Fatalf("unwireClaudeMCP: %v", err)
			}
			if len(report.Notes) != 0 {
				t.Errorf("Notes = %v, want none (nothing was unwired)", report.Notes)
			}
		})
	}
}

func TestUnwireClaudeMCP_NotesWhenGoplsRemoved(t *testing.T) {
	t.Parallel()

	repoDir := t.TempDir()
	seed := `{"mcpServers": {"gopls": {"command": "gopls", "args": ["mcp"], "cwd": "` +
		filepath.ToSlash(repoDir) + `"}}}`
	path := filepath.Join(repoDir, ".mcp.json")
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatalf("seed .mcp.json: %v", err)
	}

	var report Report
	if err := unwireClaudeMCP(repoDir, &report); err != nil {
		t.Fatalf("unwireClaudeMCP: %v", err)
	}
	if !strings.Contains(strings.Join(report.Notes, "\n"), "unwired MCP servers") {
		t.Errorf("Notes = %v, want an 'unwired MCP servers' entry", report.Notes)
	}
}

func TestGenerateGoplsSkill_ForeignBackup(t *testing.T) {
	t.Parallel()

	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("knowledge.Load: %v", err)
	}

	skillsDir := t.TempDir()
	goplsDir := filepath.Join(skillsDir, "gopls-navigation")
	const mine = "# my own gopls notes, with no ownership marker\n"
	seedFile(t, filepath.Join(goplsDir, "SKILL.md"), mine)

	var report Report
	if err = generateGoplsSkill(
		Context{Templates: templates},
		skillsDir,
		"gopls reference",
		&report,
	); err != nil {
		t.Fatalf("generateGoplsSkill: %v", err)
	}
	if len(report.Warnings) == 0 {
		t.Fatal("no backup warning reported for a foreign gopls-navigation skill")
	}
	assertNote(t, report.Warnings, "gopls-navigation")
	if !dirHoldsContent(t, goplsDir, mine) {
		t.Error("the user's own SKILL.md content is gone from the directory")
	}
}

func TestGenerateGoplsSkill_FailureAfterBackup(t *testing.T) {
	t.Parallel()

	if runtime.GOOS != "linux" {
		t.Skip("the 4096-byte PATH_MAX that forces the failure is linux's")
	}
	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("knowledge.Load: %v", err)
	}

	const name = "gopls-navigation"
	slotTail := ".gitignore" + ownedfile.BackupSuffix
	skillsDir := padPath(t, t.TempDir(), 4096-1-len(slotTail)-len(name)-1)
	goplsDir := filepath.Join(skillsDir, name)
	skillPath := filepath.Join(goplsDir, "SKILL.md")
	seedFile(t, skillPath, "# my own gopls notes\n")
	seedFile(t, filepath.Join(goplsDir, ".gitignore"), "mine\n")

	short := strings.NewReplacer(skillsDir, "<dir>")
	var report Report
	err = generateGoplsSkill(Context{Templates: templates}, skillsDir, "gopls reference", &report)
	if !errors.Is(err, syscall.ENAMETOOLONG) {
		t.Fatalf("generateGoplsSkill = %v, want ENAMETOOLONG on the .gitignore backup slot",
			short.Replace(fmt.Sprint(err)))
	}
	want := ownedfile.BackupMessage(skillPath, skillPath+ownedfile.BackupSuffix)
	if len(report.Warnings) != 1 || report.Warnings[0] != want {
		t.Errorf("Warnings = %q, want only the %s backup",
			short.Replace(strings.Join(report.Warnings, "; ")), filepath.Base(skillPath))
	}
}

func padPath(tb testing.TB, base string, length int) string {
	tb.Helper()
	for remaining := length - len(base); remaining > 0; {
		width := min(remaining-1, 200)
		if remaining-width-1 == 1 {
			width--
		}
		base = filepath.Join(base, strings.Repeat("d", width))
		remaining -= width + 1
	}
	if len(base) != length {
		tb.Fatalf("padded path is %d bytes, want %d", len(base), length)
	}
	return base
}

func dirHoldsContent(tb testing.TB, dir, content string) bool {
	tb.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		tb.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		body, readErr := os.ReadFile(filepath.Join(dir, entry.Name())) //nolint:gosec // fixture.
		if readErr == nil && string(body) == content {
			return true
		}
	}
	return false
}

func TestClaudeInstall_GoplsLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		languages detect.Set
		wantSkill bool
		wantWarn  bool
	}{
		{name: "dart project gets no gopls skill", languages: detect.NewSet(language.Dart)},
		{
			name:      "go project gets the skill when gopls is on PATH",
			languages: detect.NewSet(language.Go),
			wantSkill: mcp.GoplsOnPath(),
			wantWarn:  !mcp.GoplsOnPath(),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.Languages = testCase.languages
			ctx.NoMCP = false
			report, err := (claudeTarget{}).Install(ctx)
			if err != nil {
				t.Fatalf("Install: %v", err)
			}
			skillPath := filepath.Join(base, ".claude", "skills", "gopls-navigation", "SKILL.md")
			if _, statErr := os.Stat(skillPath); (statErr == nil) != testCase.wantSkill {
				t.Errorf("gopls skill present = %v, want %v", statErr == nil, testCase.wantSkill)
			}
			warned := strings.Contains(strings.Join(report.Warnings, "\n"), noGoplsWarning)
			if warned != testCase.wantWarn {
				t.Errorf("no-gopls warning = %v, want %v", warned, testCase.wantWarn)
			}
			mcpPath := filepath.Join(base, ".mcp.json")
			if _, statErr := os.Stat(mcpPath); statErr != nil && testCase.wantSkill {
				t.Errorf("go project with gopls must wire .mcp.json: %v", statErr)
			}
		})
	}
}

func fakeGoplsOnPath(tb testing.TB) {
	tb.Helper()
	fakeToolsOnPath(tb, "gopls")
}

func fakeToolsOnPath(tb testing.TB, names ...string) {
	tb.Helper()
	dir := tb.TempDir()
	script := "#!/bin/sh\necho fake instructions\n"
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			tb.Fatalf("write fake %s: %v", name, err)
		}
	}
	tb.Setenv("PATH", dir)
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestGoplsSkill_Branches(t *testing.T) {
	testCases := []struct {
		name          string
		languages     detect.Set
		hasGopls      bool
		wantGenerated bool
		wantWarn      bool
	}{
		{name: "no go detected", languages: detect.NewSet(language.Dart), hasGopls: true},
		{
			name:          "go with gopls on PATH",
			languages:     detect.NewSet(language.Go),
			hasGopls:      true,
			wantGenerated: true,
		},
		{
			name:      "go without gopls on PATH",
			languages: detect.NewSet(language.Go),
			wantWarn:  true,
		},
	}
	for _, testCase := range testCases {
		//nolint:paralleltest // shares the process PATH.
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.hasGopls {
				fakeGoplsOnPath(t)
			} else {
				t.Setenv("PATH", "")
			}
			ctx := newTestContext(t, t.TempDir(), []string{"go-style"})
			ctx.Languages = testCase.languages

			var report Report
			dest := t.TempDir()
			if err := goplsSkill(ctx, dest, &report); err != nil {
				t.Fatalf("goplsSkill: %v", err)
			}
			_, statErr := os.Stat(filepath.Join(dest, "gopls-navigation", "SKILL.md"))
			if generated := statErr == nil; generated != testCase.wantGenerated {
				t.Errorf("skill generated = %v, want %v", statErr == nil, testCase.wantGenerated)
			}
			warned := strings.Contains(strings.Join(report.Warnings, "\n"), noGoplsWarning)
			if warned != testCase.wantWarn {
				t.Errorf("warned = %v, want %v (%v)", warned, testCase.wantWarn, report.Warnings)
			}
		})
	}
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestWireClaudeMCP_NotesWiredServers(t *testing.T) {
	fakeGoplsOnPath(t)
	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.Languages = detect.NewSet(language.Go)

	var report Report
	if err := wireClaudeMCP(ctx, filepath.Join(base, ".claude", "skills"), &report); err != nil {
		t.Fatalf("wireClaudeMCP: %v", err)
	}
	want := "wired MCP servers (gopls) into " + filepath.Join(base, ".mcp.json")
	if len(report.Notes) != 1 || report.Notes[0] != want {
		t.Errorf("Notes = %q, want [%q]", report.Notes, want)
	}
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestWireClaudeMCP_GlobalWritesNoMCPFile(t *testing.T) {
	fakeGoplsOnPath(t)
	home := t.TempDir()
	ctx := newTestContext(t, home, []string{"go-style"})
	ctx.Languages = detect.NewSet(language.Go)
	ctx.Global = true
	skillsDir := filepath.Join(home, ".claude", "skills")

	var report Report
	if err := wireClaudeMCP(ctx, skillsDir, &report); err != nil {
		t.Fatalf("wireClaudeMCP: %v", err)
	}

	const wantNote = "add the gopls MCP server for every project with: " +
		"claude mcp add --scope user gopls -- gopls mcp"
	if len(report.Notes) != 1 || report.Notes[0] != wantNote {
		t.Errorf("Notes = %q, want [%q]", report.Notes, wantNote)
	}
	for _, name := range []string{".mcp.json", ".gitignore"} {
		if _, err := os.Stat(filepath.Join(home, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("global install wrote %s under the home directory, stat err = %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(skillsDir, "gopls-navigation", "SKILL.md")); err != nil {
		t.Errorf("the gopls skill is still generated: %v", err)
	}
}

func TestWireTrackerMCP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		tracker  bool
		global   bool
		seed     string
		wantFile bool
		wantNote bool
	}{
		{name: "not opted in", tracker: false},
		{name: "opted in", tracker: true, wantFile: true, wantNote: true},
		{name: "global install never writes a project file", tracker: true, global: true},
		{
			name: "user entry kept, no note", tracker: true, wantFile: true,
			seed: `{"mcpServers":{"tracker":{"type":"http","url":"https://own.example.test/mcp"}}}`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			path := filepath.Join(base, ".mcp.json")
			if testCase.seed != "" {
				if err := os.WriteFile(path, []byte(testCase.seed), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.TrackerMCP = testCase.tracker
			ctx.Global = testCase.global

			var report Report
			if err := wireTrackerMCP(ctx, &report); err != nil {
				t.Fatalf("wireTrackerMCP: %v", err)
			}
			raw, readErr := os.ReadFile(path)
			if (readErr == nil) != testCase.wantFile {
				t.Errorf("file present = %v, want %v", readErr == nil, testCase.wantFile)
			}
			if testCase.seed == "" && testCase.wantFile &&
				!strings.Contains(string(raw), "${TRACKER_TOKEN}") {
				t.Errorf(".mcp.json = %s, want the token reference", raw)
			}
			noted := strings.Contains(strings.Join(report.Notes, "\n"), "tracker")
			if noted != testCase.wantNote {
				t.Errorf("tracker note = %v, want %v (%q)", noted, testCase.wantNote, report.Notes)
			}
		})
	}
}

func TestWireClaudeMCP_WiresTracker(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.TrackerMCP = true

	var report Report
	if err := wireClaudeMCP(ctx, filepath.Join(base, ".claude", "skills"), &report); err != nil {
		t.Fatalf("wireClaudeMCP: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, ".mcp.json")); err != nil {
		t.Errorf("install did not write the tracker entry: %v", err)
	}
}

func TestWarnMissingMCP(t *testing.T) {
	t.Parallel()

	const goplsWarning = "warning: skill gopls-navigation uses MCP server gopls, " +
		"which this project does not configure"
	testCases := []struct {
		name    string
		project string
		user    string
		global  bool
		want    []string
	}{
		{name: "not configured anywhere", want: []string{goplsWarning}},
		{name: "project configures it", project: `{"mcpServers":{"gopls":{}}}`},
		{name: "user scope configures it", user: `{"mcpServers":{"gopls":{}}}`},
		{name: "a global install has no project to check", global: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			skillDir := filepath.Join(base, ".claude", "skills", "gopls-navigation")
			if err := os.MkdirAll(skillDir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(
				filepath.Join(skillDir, "SKILL.md"),
				[]byte("x"),
				0o600,
			); err != nil {
				t.Fatal(err)
			}
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.Global = testCase.global
			ctx.UserClaudeJSON = filepath.Join(base, "home", ".claude.json")
			if testCase.project != "" {
				seedFile(t, filepath.Join(base, ".mcp.json"), testCase.project)
			}
			if testCase.user != "" {
				seedFile(t, ctx.UserClaudeJSON, testCase.user)
			}

			var report Report
			warnMissingMCP(ctx, filepath.Join(base, ".claude", "skills"), &report)
			if !slices.Equal(report.Warnings, testCase.want) {
				t.Errorf("Warnings = %q, want %q", report.Warnings, testCase.want)
			}
		})
	}
}

func TestClaudeInstall_WarnsEvenWithNoMCP(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	skillDir := filepath.Join(base, ".claude", "skills", "gopls-navigation")
	if err := os.MkdirAll(skillDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.NoMCP = true

	report, err := (claudeTarget{}).Install(ctx)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !strings.Contains(strings.Join(report.Warnings, "\n"), "uses MCP server gopls") {
		t.Errorf("Warnings = %q, want the missing gopls server", report.Warnings)
	}
}
