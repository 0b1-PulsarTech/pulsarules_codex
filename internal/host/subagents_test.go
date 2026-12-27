package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk/disktest"
)

type subagentTarget struct {
	name    string
	target  Target
	dir     string
	file    string
	foreign string
}

func subagentTargets() []subagentTarget {
	return []subagentTarget{
		{"claude", claudeTarget{}, ".claude/agents", "scout.md", "mine.md"},
		{"codex", codexTarget{}, ".codex/agents", "scout.toml", "mine.toml"},
		{"opencode", opencodeTarget{}, ".opencode/agents", "scout.md", "mine.md"},
		{"cursor", cursorTarget{}, ".cursor/agents", "scout.md", "mine.md"},
		{"antigravity", antigravityTarget{}, ".agents/agents", "scout.md", "mine.md"},
	}
}

func TestSubagents_InstallThenUninstallKeepsForeignAgents(t *testing.T) {
	t.Parallel()

	for _, testCase := range subagentTargets() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			dir := filepath.Join(base, testCase.dir)
			foreign := filepath.Join(dir, testCase.foreign)
			seedFile(t, foreign, "my agent\n")
			ctx := subagentContext(t, base, "scout", "reviewer")
			if _, err := testCase.target.Install(ctx); err != nil {
				t.Fatalf("install: %v", err)
			}
			assertPresent(t, filepath.Join(dir, testCase.file))

			uctx := UninstallContext{Index: ctx.Index, Base: base}
			if _, err := testCase.target.Uninstall(uctx); err != nil {
				t.Fatalf("uninstall: %v", err)
			}
			disktest.AssertMissing(t, filepath.Join(dir, testCase.file))
			assertPresent(t, foreign)
		})
	}
}

func TestSubagents_UninstallLeavesFilesThatOnlyMentionTheMarker(t *testing.T) {
	t.Parallel()

	for _, testCase := range subagentTargets() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := subagentContext(t, base, "reviewer")
			if _, err := testCase.target.Install(ctx); err != nil {
				t.Fatalf("install: %v", err)
			}
			const mention = "Skip files that say Installed by pulsarules_cli.\n"
			mine := filepath.Join(base, testCase.dir, testCase.foreign)
			seedFile(t, mine, mention)
			uctx := UninstallContext{Index: ctx.Index, Base: base}
			if _, err := testCase.target.Uninstall(uctx); err != nil {
				t.Fatalf("uninstall: %v", err)
			}
			got, err := os.ReadFile(mine)
			if err != nil || string(got) != mention {
				t.Errorf("user file = %q, %v, want it untouched", got, err)
			}
		})
	}
}

func TestSubagents_KeepSkillsKeepsAgents(t *testing.T) {
	t.Parallel()

	for _, testCase := range subagentTargets() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := subagentContext(t, base, "scout")
			if _, err := testCase.target.Install(ctx); err != nil {
				t.Fatalf("install: %v", err)
			}
			uctx := UninstallContext{Index: ctx.Index, Base: base, KeepSkills: true}
			if _, err := testCase.target.Uninstall(uctx); err != nil {
				t.Fatalf("uninstall: %v", err)
			}
			assertPresent(t, filepath.Join(base, testCase.dir, testCase.file))
		})
	}
}

func TestSubagents_GlobalPaths(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		target Target
		file   string
		scope  func(ctx *Context, uctx *UninstallContext, userDir string)
	}{
		{
			"claude",
			claudeTarget{},
			"scout.md",
			func(ctx *Context, uctx *UninstallContext, userDir string) {
				ctx.ClaudeDir, ctx.UserClaudeDir, uctx.ClaudeDir = userDir, userDir, userDir
			},
		},
		{
			"codex",
			codexTarget{},
			"scout.toml",
			func(ctx *Context, uctx *UninstallContext, userDir string) {
				ctx.CodexDir, uctx.CodexDir = userDir, userDir
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			userDir := filepath.Join(t.TempDir(), "user-dir")
			ctx := subagentContext(t, home, "scout")
			uctx := UninstallContext{Index: ctx.Index, Base: home, Global: true}
			ctx.Global = true
			testCase.scope(&ctx, &uctx, userDir)
			if _, err := testCase.target.Install(ctx); err != nil {
				t.Fatalf("install: %v", err)
			}
			path := filepath.Join(userDir, "agents", testCase.file)
			assertPresent(t, path)
			disktest.AssertMissing(t, filepath.Join(userDir, "agents", ".gitignore"))
			if _, err := testCase.target.Uninstall(uctx); err != nil {
				t.Fatalf("uninstall: %v", err)
			}
			disktest.AssertMissing(t, path)
		})
	}
}

func TestSubagents_AntigravityGlobalPath(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	ctx := subagentContext(t, home, "scout")
	ctx.Global = true
	if _, err := (antigravityTarget{}).Install(ctx); err != nil {
		t.Fatalf("install: %v", err)
	}
	path := filepath.Join(home, ".gemini", "config", "agents", "scout.md")
	assertPresent(t, path)
	uctx := UninstallContext{Index: ctx.Index, Base: home, Global: true}
	if _, err := (antigravityTarget{}).Uninstall(uctx); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	disktest.AssertMissing(t, path)
}

func TestSubagents_CodexReportsTheLimitsNote(t *testing.T) {
	t.Parallel()

	report, err := (codexTarget{}).Install(subagentContext(t, t.TempDir(), "scout"))
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	assertNote(t, report.Notes, "codex cannot enforce tool limits on agents")
}

func TestSubagents_CursorNotesTheModelAndTheLimits(t *testing.T) {
	t.Parallel()

	report, err := (cursorTarget{}).Install(subagentContext(t, t.TempDir(), "scout"))
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	assertNote(t, report.Notes, "cursor agents inherit the session model")
	assertNote(t, report.Notes, "blocks state-changing shell commands")
	assertNote(t, report.Notes, "planner and reproducer limits are stated in their prompts")
}

func TestSubagents_AntigravityNotesTheMissingToolList(t *testing.T) {
	t.Parallel()

	report, err := (antigravityTarget{}).Install(subagentContext(t, t.TempDir(), "scout"))
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	assertNote(t, report.Notes, "antigravity agents set no tools allow-list")
	assertNote(t, report.Notes, "limits are stated in each prompt")
}

func TestSubagents_OpencodeNotesTheModelAndRefusesGlobal(t *testing.T) {
	t.Parallel()

	report, err := (opencodeTarget{}).Install(subagentContext(t, t.TempDir(), "scout"))
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	assertNote(t, report.Notes, "opencode inherits the session model")
	if err = NewRegistry().CheckGlobal([]string{"opencode"}); err == nil {
		t.Error("a global opencode install must be refused")
	}
}

func TestSubagents_UninstallRunsEveryRemoverAndReportsTheFailure(t *testing.T) {
	t.Parallel()

	for _, testCase := range subagentTargets()[:2] {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := subagentContext(t, base, "scout")
			ctx.IDs = []string{"commits"}
			if _, err := testCase.target.Install(ctx); err != nil {
				t.Fatalf("install: %v", err)
			}
			broken := filepath.Join(base, testCase.dir, testCase.file)
			if err := os.Remove(broken); err != nil {
				t.Fatalf("remove: %v", err)
			}
			if err := os.Mkdir(broken, 0o750); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			_, err := testCase.target.Uninstall(UninstallContext{Index: ctx.Index, Base: base})
			if err == nil || !strings.Contains(err.Error(), "remove subagent") {
				t.Fatalf("uninstall err = %v, want the agent removal failure", err)
			}
			if skills, globErr := filepath.Glob(
				filepath.Join(base, "*", "skills", "commits"),
			); globErr != nil ||
				len(skills) != 0 {
				t.Errorf("skills left behind after the failed agent removal: %v", skills)
			}
		})
	}
}

func TestSubagents_UserDirIsNotAnOverrideOfItself(t *testing.T) {
	t.Parallel()

	home := t.TempDir()
	ctx := subagentContext(t, home, "scout")
	ctx.UserClaudeDir = filepath.Join(home, ".claude")
	seedFile(t, filepath.Join(home, ".claude", "agents", "scout.md"), "mine\n")
	report, err := (claudeTarget{}).Install(ctx)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	assertNote(
		t,
		report.Warnings,
		"left "+filepath.Join(home, ".claude", "agents", "scout.md")+" alone",
	)
	if strings.Contains(strings.Join(report.Warnings, "\n"), "overrides your user agent") {
		t.Errorf("warnings = %v, want no override advisory", report.Warnings)
	}
}
