package host

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

func TestSharedSkillsOutliveTheFirstUninstall(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		first  Target
		second Target
	}{
		{name: "antigravity first", first: antigravityTarget{}, second: codexTarget{}},
		{name: "codex first", first: codexTarget{}, second: antigravityTarget{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := newTestContext(t, t.TempDir(), []string{"go-style"})
			ctx.NoHooks = false
			skill := filepath.Join(ctx.Base, ".agents/skills/go-style/SKILL.md")
			seedFile(t, filepath.Join(ctx.Base, ".agents/rules/mine.md"), "my rule")
			for _, target := range []Target{codexTarget{}, antigravityTarget{}} {
				if _, err := target.Install(ctx); err != nil {
					t.Fatalf("%s install: %v", target.Name(), err)
				}
			}
			uninstallBoth(t, ctx, testCase.first)
			if !exists(t, skill) {
				t.Errorf("%s uninstall removed skills %s still uses", testCase.first.Name(),
					testCase.second.Name())
			}
			uninstallBoth(t, ctx, testCase.second)
			if exists(t, skill) {
				t.Errorf("skills left after both uninstalls")
			}
		})
	}
}

//nolint:paralleltest // fakeGoplsOnPath needs t.Setenv, which bars t.Parallel.
func TestAntigravityInstall_WarnsOnAUserServerOfTheSameName(t *testing.T) {
	fakeGoplsOnPath(t)
	base := t.TempDir()
	config := filepath.Join(base, ".agents/mcp_config.json")
	const seed = `{"mcpServers":{"gopls":{"command":"/opt/acme/gopls"}}}`
	seedFile(t, config, seed)
	ctx := newTestContext(t, base, []string{"go-style"})
	ctx.NoMCP = false
	ctx.Languages = detect.NewSet(language.Go)
	report, err := (antigravityTarget{}).Install(ctx)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !hasWarning(report.Warnings, "already defines gopls") {
		t.Errorf("Warnings = %q, want the clash named", report.Warnings)
	}
	got, readErr := os.ReadFile(config) //nolint:gosec // test.
	if readErr != nil || string(got) != seed {
		t.Errorf("config = %q (%v), want it untouched", got, readErr)
	}
}

func TestReleaseGoWork_GlobalAntigravityConfigHoldsTheWork(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	ctx := twoModuleProject(t)
	work, err := mcp.GoWork(ctx.Base, ctx.GoModules)
	if err != nil {
		t.Fatalf("GoWork: %v", err)
	}
	config := filepath.Join(ctx.Base, ".gemini/config/mcp_config.json")
	seedFile(t, config, `{"mcpServers":{"gopls":{"env":{"GOWORK":"`+work+`"}}}}`)
	var report Report
	releaseGoWork(UninstallContext{Base: ctx.Base, Global: true}, &report)
	if _, err = os.Stat(work); err != nil {
		t.Errorf("go.work removed while the global antigravity config names it: %v", err)
	}
}
