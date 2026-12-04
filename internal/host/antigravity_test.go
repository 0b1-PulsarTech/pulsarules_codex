package host

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func TestAntigravityTargetNameAndPresent(t *testing.T) {
	t.Parallel()

	if got := (antigravityTarget{}).Name(); got != "antigravity" {
		t.Fatalf("Name() = %q, want antigravity", got)
	}
	testCases := []struct {
		name        string
		seed        string
		wantPresent bool
	}{
		{name: "rules dir", seed: ".agents/rules/own.md", wantPresent: true},
		{name: "mcp config", seed: ".agents/mcp_config.json", wantPresent: true},
		{name: "skills alone belong to codex", seed: ".agents/skills/x/SKILL.md"},
		{name: "untouched project"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			if testCase.seed != "" {
				seedFile(t, filepath.Join(base, testCase.seed), "x")
			}
			if got := (antigravityTarget{}).Present(base); got != testCase.wantPresent {
				t.Errorf("Present = %v, want %v", got, testCase.wantPresent)
			}
		})
	}
}

func TestAntigravityInstall_ScopeLayouts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		global bool
		root   string
	}{
		{name: "project", root: ".agents"},
		{name: "global", global: true, root: ".gemini/config"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			ctx := newTestContext(t, base, []string{"go-style"})
			ctx.Global = testCase.global
			if _, err := (antigravityTarget{}).Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			skill := filepath.Join(base, testCase.root, "skills/go-style/SKILL.md")
			rule := filepath.Join(base, testCase.root, "rules/pulsarules.md")
			if !exists(t, skill) {
				t.Errorf("missing %s", skill)
			}
			body, err := os.ReadFile(rule) //nolint:gosec // test fixture.
			if err != nil || !strings.Contains(string(body), "trigger: always_on") ||
				!strings.Contains(string(body), ownedfile.Marker) {
				t.Errorf("rule %s = %q (%v), want an always_on stamped rule", rule, body, err)
			}
			if exists(t, filepath.Join(base, "AGENTS.md")) {
				t.Error("antigravity writes its own rule, never the root AGENTS.md")
			}
			if _, err = (antigravityTarget{}).Uninstall(UninstallContext{
				Base: base, Global: testCase.global,
			}); err != nil {
				t.Fatalf("Uninstall: %v", err)
			}
			left := base
			if testCase.global {
				left = filepath.Join(base, testCase.root)
			}
			if entries, _ := os.ReadDir(left); len(entries) != 0 {
				t.Errorf("%s after uninstall = %v, want it empty", left, entries)
			}
			if testCase.global && !exists(t, left) {
				t.Errorf("uninstall removed the user's %s", left)
			}
		})
	}
}

func TestAntigravityInstall_KeepsAForeignRule(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	rule := filepath.Join(base, ".gemini/config/rules/pulsarules.md")
	const mine = "---\ntrigger: manual\n---\nmy own rule\n"
	seedFile(t, rule, mine)
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.Global = true
	if _, err := (antigravityTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if _, err := (antigravityTarget{}).Uninstall(
		UninstallContext{Base: base, Global: true},
	); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if got, err := os.ReadFile(rule); err != nil || string(got) != mine { //nolint:gosec // test.
		t.Errorf("foreign rule = %q (%v), want it untouched", got, err)
	}
}

func TestAntigravityUninstall_KeepSkillsKeepsSkillsAndRule(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	ctx := newTestContext(t, base, []string{"go-style"})
	if _, err := (antigravityTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if _, err := (antigravityTarget{}).Uninstall(UninstallContext{
		Base: base, KeepSkills: true,
	}); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	for _, want := range []string{".agents/skills/go-style/SKILL.md", ".agents/rules/pulsarules.md"} {
		if !exists(t, filepath.Join(base, want)) {
			t.Errorf("--keep-skills removed %s", want)
		}
	}
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestAntigravityInstall_WiresGoplsIntoMCPConfig(t *testing.T) {
	fakeGoplsOnPath(t)
	for _, global := range []bool{false, true} {
		base := t.TempDir()
		ctx := newTestContext(t, base, []string{"go-style"})
		ctx.NoMCP, ctx.Global = false, global
		ctx.Languages = detect.NewSet(language.Go)
		if _, err := (antigravityTarget{}).Install(ctx); err != nil {
			t.Fatalf("Install: %v", err)
		}
		root := ".agents"
		if global {
			root = ".gemini/config"
		}
		config, err := os.ReadFile(
			filepath.Join(base, root, "mcp_config.json"),
		) //nolint:gosec // test.
		if err != nil || !strings.Contains(string(config), `"command": "gopls"`) {
			t.Fatalf(
				"global=%v mcp_config.json = %q (%v), want the gopls server",
				global,
				config,
				err,
			)
		}
		if !exists(t, filepath.Join(base, root, "skills/gopls-navigation/SKILL.md")) {
			t.Errorf(
				"global=%v: the gopls-navigation skill is generated next to the others",
				global,
			)
		}
		if _, err = (antigravityTarget{}).Uninstall(
			UninstallContext{Base: base, Global: global},
		); err != nil {
			t.Fatalf("Uninstall: %v", err)
		}
		left := base
		if global {
			left = filepath.Join(base, ".gemini/config")
		}
		if entries, _ := os.ReadDir(left); len(entries) != 0 {
			t.Errorf("global=%v %s after uninstall = %v, want it empty", global, left, entries)
		}
	}
}

func TestAntigravityInstall_UnparseableMCPConfigWarns(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	config := filepath.Join(base, ".gemini/config/mcp_config.json")
	seedFile(t, config, "{not json")
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.NoMCP, ctx.Global = false, true
	ctx.Languages = detect.NewSet(language.Go)
	if _, err := (antigravityTarget{}).Install(ctx); err != nil {
		t.Fatalf("Install: %v", err)
	}
	report, err := (antigravityTarget{}).Uninstall(UninstallContext{Base: base, Global: true})
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if !hasWarning(report.Warnings, "not valid JSON") {
		t.Errorf("Warnings = %q, want the unparseable config named", report.Warnings)
	}
	if got, readErr := os.ReadFile(
		config,
	); readErr != nil ||
		string(got) != "{not json" { //nolint:gosec // test.
		t.Errorf("config = %q (%v), want it untouched", got, readErr)
	}
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestUninstall_GoWorkStaysWhileAntigravityNamesIt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fakeGoplsOnPath(t)
	ctx := twoModuleProject(t)
	for _, target := range []Target{claudeTarget{}, antigravityTarget{}} {
		if _, err := target.Install(ctx); err != nil {
			t.Fatalf("%s install: %v", target.Name(), err)
		}
	}
	raw, err := os.ReadFile(
		filepath.Join(ctx.Base, ".agents/mcp_config.json"),
	) //nolint:gosec // test.
	if err != nil {
		t.Fatalf("read mcp_config.json: %v", err)
	}
	_, rest, found := strings.Cut(string(raw), `"GOWORK": "`)
	path, _, closed := strings.Cut(rest, `"`)
	if !found || !closed {
		t.Fatalf("mcp_config.json names no GOWORK:\n%s", raw)
	}

	uninstallBoth(t, ctx, claudeTarget{})
	if _, err = os.Stat(path); err != nil {
		t.Errorf("claude uninstall removed the go.work antigravity still names: %v", err)
	}
	uninstallBoth(t, ctx, antigravityTarget{})
	if _, err = os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("go.work still there after both uninstalls: %v", err)
	}
}
