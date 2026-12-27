package host

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claudelocal"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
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

func TestGenerateSkill_ForeignBackup(t *testing.T) {
	t.Parallel()

	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("knowledge.Load: %v", err)
	}

	skillsDir := t.TempDir()
	goplsDir := filepath.Join(skillsDir, "dart-navigation")
	const mine = "# my own notes, with no ownership marker\n"
	seedFile(t, filepath.Join(goplsDir, "SKILL.md"), mine)

	var report Report
	ctx := newTestContext(t, t.TempDir(), nil)
	ctx.Templates = templates
	if err = generateSkill(ctx, dartSkill(t, ctx), skillsDir, &report); err != nil {
		t.Fatalf("generateSkill: %v", err)
	}
	if len(report.Warnings) == 0 {
		t.Fatal("no backup warning reported for a foreign dart-navigation skill")
	}
	assertNote(t, report.Warnings, "dart-navigation")
	if !dirHoldsContent(t, goplsDir, mine) {
		t.Error("the user's own SKILL.md content is gone from the directory")
	}
}

func TestGenerateSkill_FailureAfterBackup(t *testing.T) {
	t.Parallel()

	if runtime.GOOS != "linux" {
		t.Skip("the 4096-byte PATH_MAX that forces the failure is linux's")
	}
	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("knowledge.Load: %v", err)
	}

	const name = "dart-navigation"
	slotTail := ".gitignore" + ownedfile.BackupSuffix
	skillsDir := padPath(t, t.TempDir(), 4096-1-len(slotTail)-len(name)-1)
	goplsDir := filepath.Join(skillsDir, name)
	skillPath := filepath.Join(goplsDir, "SKILL.md")
	seedFile(t, skillPath, "# my own notes\n")
	seedFile(t, filepath.Join(goplsDir, ".gitignore"), "mine\n")

	short := strings.NewReplacer(skillsDir, "<dir>")
	var report Report
	ctx := newTestContext(t, t.TempDir(), nil)
	ctx.Templates = templates
	err = generateSkill(ctx, dartSkill(t, ctx), skillsDir, &report)
	if !errors.Is(err, syscall.ENAMETOOLONG) {
		t.Fatalf("generateSkill = %v, want ENAMETOOLONG on the .gitignore backup slot",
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
			wantSkill: process.OnPath(mcp.GoplsBinary),
			wantWarn:  !process.OnPath(mcp.GoplsBinary),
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
			warned := strings.Contains(strings.Join(report.Warnings, "\n"), noGoplsWarning())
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

func TestWarnMissingMCP(t *testing.T) {
	t.Parallel()

	const goplsWarning = "warning: skill gopls-navigation uses MCP server gopls, " +
		"which this project does not configure"
	testCases := []struct {
		name    string
		project string
		user    string
		codex   string
		global  bool
		want    []string
	}{
		{name: "not configured anywhere", want: []string{goplsWarning}},
		{
			name:  "only a Codex config.toml configures it",
			codex: "[mcp_servers.gopls]\ncommand = \"gopls\"\n",
			want:  []string{goplsWarning},
		},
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
			userJSON := filepath.Join(base, "home", ".claude.json")
			if testCase.project != "" {
				seedFile(t, filepath.Join(base, ".mcp.json"), testCase.project)
			}
			if testCase.user != "" {
				seedFile(t, userJSON, testCase.user)
			}
			codexDir := filepath.Join(base, ".codex")
			if testCase.codex != "" {
				seedFile(t, filepath.Join(codexDir, "config.toml"), testCase.codex)
			}
			ctx.FactInputs = projectfacts.Inputs{
				Root:      base,
				MCPFiles:  []string{filepath.Join(base, ".mcp.json"), userJSON},
				CodexDirs: []string{codexDir},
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

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestClaudeInstall_SeesTheServerItJustWired(t *testing.T) {
	fakeGoplsOnPath(t)
	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.Languages = detect.NewSet(language.Go)
	ctx.NoMCP = false
	ctx.FactInputs = projectfacts.Inputs{
		Root:     base,
		MCPFiles: []string{filepath.Join(base, ".mcp.json")},
	}

	report, err := (claudeTarget{}).Install(ctx)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if got := strings.Join(report.Warnings, "\n"); strings.Contains(got, "uses MCP server gopls") {
		t.Errorf("Warnings = %q, want none for the gopls server this install wired", got)
	}
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestWireClaudeMCP_WarnsWithThePinnedInstallCommand(t *testing.T) {
	fakeToolsOnPath(t, "agent-lsp", "tsgo")
	tyDir := filepath.Dir(mustLookPath(t, "agent-lsp"))
	if err := os.WriteFile(
		filepath.Join(tyDir, "ty"), []byte("#!/bin/sh\necho ty 0.0.67\n"), 0o700,
	); err != nil {
		t.Fatalf("write fake ty: %v", err)
	}
	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.Languages = detect.NewSet(language.Python, language.TypeScript)

	var report Report
	skills := filepath.Join(base, "skills")
	if err := wireClaudeMCP(ctx, skills, &report); err != nil {
		t.Fatalf("wireClaudeMCP: %v", err)
	}
	warned := strings.Join(report.Warnings, "\n")
	for _, want := range []string{
		"ty 0.0.67 on PATH, pinned 0.0.84 (install: uv tool install ty@0.0.84)",
		"agent-lsp unknown on PATH, pinned v0.30.0 (install: go install " +
			"github.com/blackwell-systems/agent-lsp/cmd/agent-lsp@v0.30.0)",
		"tsgo unknown on PATH, pinned v0.0.0-20260820064610-89d5d5b2849a (install: go install " +
			"github.com/microsoft/typescript-go/cmd/tsgo@v0.0.0-20260820064610-89d5d5b2849a)",
	} {
		if !strings.Contains(warned, want) {
			t.Errorf("warnings lack %q:\n%s", want, warned)
		}
	}
	raw, err := os.ReadFile(filepath.Join(base, ".mcp.json")) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read .mcp.json: %v", err)
	}
	for _, want := range []string{
		`"python:ty,server"`, `"typescript:tsgo,--lsp,--stdio"`, `"alwaysLoad": true`,
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf(".mcp.json lacks %s:\n%s", want, raw)
		}
	}
}

type recordingClaude struct{ added []string }

func (rec *recordingClaude) Add(_, name string, _ claudelocal.Entry) error {
	rec.added = append(rec.added, name)
	return nil
}

func (rec *recordingClaude) Remove(_, _ string) error { return nil }

func TestWriteMCPServers_UsesClaudeLocalScopeWhenPresent(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	rec := &recordingClaude{}
	plan := mcpserver.Plan{Servers: []mcpserver.Server{{Name: "gopls", Command: "gopls"}}}
	ctx := Context{Base: base, Claude: rec, ClaudeJSON: filepath.Join(base, "none.json")}

	wired, err := writeMCPServers(ctx, plan, &Report{})

	_, statErr := os.Stat(filepath.Join(base, ".mcp.json"))
	if err != nil || statErr == nil || !slices.Equal(wired, rec.added) || len(wired) != 1 {
		t.Errorf("wired = %v, added = %v, err = %v, .mcp.json stat = %v; want local only",
			wired, rec.added, err, statErr)
	}
}

func mustLookPath(tb testing.TB, name string) string {
	tb.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		tb.Fatalf("look up %q: %v", name, err)
	}
	return path
}
