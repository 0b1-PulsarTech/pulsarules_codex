package flags

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/summarycache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/profile"
)

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestReadEnvironment(t *testing.T) {
	t.Setenv("PULSARULES_PROJECT_DIR", "/project")
	t.Setenv("PULSARULES_SKILLS_DIR", "/skills")
	t.Setenv("PULSARULES_MCP_CONFIG", "/project/.mcp.json")
	t.Setenv("PULSARULES_HOOK_PROFILE", "coordinator")
	t.Setenv("PULSARULES_TRACKER_SERVER", "acme-tracker")
	t.Setenv("PULSARULES_LOG_PATH", "/log/path")
	t.Setenv("PULSARULES_LOG_LEVEL", "debug")
	t.Setenv("PULSARULES_HOOK_DIALECT", "codex")
	t.Setenv("PULSARULES_OVERLAYS", "a,b")
	t.Setenv("PULSARULES_LINTER", "golangci")
	t.Setenv("PULSARULES_VXC", " /opt/vxc ")
	t.Setenv("PULSARULES_SUMMARY_CACHE", "off")
	t.Setenv("HOME", "/home/user")
	t.Setenv("CLAUDE_CONFIG_DIR", "/claude/config")
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	t.Setenv("CODEX_HOME", "/codex/home")
	bin := t.TempDir()
	stub := filepath.Join(bin, "claude")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatalf("stub claude: %v", err)
	}
	t.Setenv("PATH", bin)

	wantUserDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir: %v", err)
	}
	want := Environment{
		Home:          "/home/user",
		ConfigDir:     "/claude/config",
		CodexHome:     "/codex/home",
		ClaudePath:    stub,
		ProjectDir:    "/project",
		SkillsDir:     "/skills",
		MCPConfig:     "/project/.mcp.json",
		TrackerServer: "acme-tracker",
		LogPath:       "/log/path",
		LogLevel:      "debug",
		HookDialect:   "codex",
		HookProfile:   profile.Coordinator,
		Overlays:      "a,b",
		Linter: golangcilint.Selection{
			Runner: golangcilint.RunnerGolangci, VXCPath: "/opt/vxc",
		},
		UserConfigDir: wantUserDir,
		XDGConfigHome: "/xdg",
	}
	if got := ReadEnvironment(); got != want {
		t.Errorf("ReadEnvironment() = %+v, want %+v", got, want)
	}
}

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestReadEnvironment_Unset(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux resolves the user config dir from XDG_CONFIG_HOME and HOME alone")
	}
	for _, name := range []string{
		"PULSARULES_PROJECT_DIR", "PULSARULES_SKILLS_DIR", "PULSARULES_MCP_CONFIG", "PULSARULES_TRACKER_SERVER",
		"PULSARULES_LOG_PATH", "PULSARULES_LOG_LEVEL", "PULSARULES_HOOK_DIALECT", "HOME", "CLAUDE_CONFIG_DIR",
		"CODEX_HOME", "PULSARULES_LINTER", "PULSARULES_VXC", "PULSARULES_SUMMARY_CACHE",
	} {
		t.Setenv(name, "")
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("PATH", t.TempDir())
	want := Environment{
		Linter:       golangcilint.Selection{Runner: golangcilint.RunnerAuto},
		SummaryLimit: summarycache.LimitDefault,
	}
	if got := ReadEnvironment(); got != want {
		t.Errorf("ReadEnvironment() = %+v, want %+v", got, want)
	}
}

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestReadEnvironment_HookDialect(t *testing.T) {
	testCases := []struct {
		name        string
		raw         string
		want        string
		wantNotices int
	}{
		{"unset", "", "", 0},
		{"codex", "codex", "codex", 0},
		{"upper case and padded", "  CoDeX\n", "codex", 0},
		{"claude", "claude", "claude", 0},
		{"antigravity", "antigravity", "antigravity", 0},
		{"opencode", "opencode", "opencode", 0},
		{"unknown falls back to claude with one notice", "gemini", "claude", 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PULSARULES_HOOK_DIALECT", testCase.raw)
			notice := captureStderr(t, func() {
				if got := ReadEnvironment().HookDialect; got != testCase.want {
					t.Errorf("HookDialect = %q, want %q", got, testCase.want)
				}
			})
			if got := strings.Count(notice, "\n"); got != testCase.wantNotices {
				t.Errorf("stderr = %q, want %d notice lines", notice, testCase.wantNotices)
			}
		})
	}
}

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestReadEnvironment_HookProfile(t *testing.T) {
	testCases := []struct {
		name        string
		raw         string
		want        profile.Name
		wantNotices int
	}{
		{"unset", "", profile.Full, 0},
		{"coordinator padded", " coordinator\n", profile.Coordinator, 0},
		{"unknown falls back to full with one notice", "reviewer", profile.Full, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PULSARULES_HOOK_PROFILE", testCase.raw)
			notice := captureStderr(t, func() {
				if got := ReadEnvironment().HookProfile; got != testCase.want {
					t.Errorf("HookProfile = %q, want %q", got, testCase.want)
				}
			})
			if got := strings.Count(notice, "\n"); got != testCase.wantNotices {
				t.Errorf("stderr = %q, want %d notice lines", notice, testCase.wantNotices)
			}
		})
	}
}

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestReadEnvironment_Linter(t *testing.T) {
	testCases := []struct {
		name        string
		raw         string
		want        golangcilint.Runner
		wantNotices int
	}{
		{"unset", "", golangcilint.RunnerAuto, 0},
		{"vxc padded", " vxc\n", golangcilint.RunnerVXC, 0},
		{"golangci", "golangci", golangcilint.RunnerGolangci, 0},
		{"unknown falls back to auto with one notice", "golangci-lint", golangcilint.RunnerAuto, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PULSARULES_LINTER", testCase.raw)
			notice := captureStderr(t, func() {
				if got := ReadEnvironment().Linter.Runner; got != testCase.want {
					t.Errorf("Linter.Runner = %q, want %q", got, testCase.want)
				}
			})
			if got := strings.Count(notice, "\n"); got != testCase.wantNotices {
				t.Errorf("stderr = %q, want %d notice lines", notice, testCase.wantNotices)
			}
		})
	}
}

func captureStderr(t *testing.T, run func()) string {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatalf("create stderr capture: %v", err)
	}
	original := os.Stderr
	os.Stderr = file
	run()
	os.Stderr = original
	captured, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("read stderr capture: %v", err)
	}
	return string(captured)
}

func TestEnvironment_LocalClaude(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		env        Environment
		wantClient bool
		wantJSON   string
	}{
		{
			"no claude command",
			Environment{Home: "/work/acme/home"},
			false,
			"/work/acme/home/.claude.json",
		},
		{
			"command found",
			Environment{Home: "/work/acme/home", ClaudePath: "/opt/acme/claude"},
			true, "/work/acme/home/.claude.json",
		},
		{
			"config dir wins",
			Environment{Home: "/work/acme/home", ConfigDir: "/work/acme/cfg", ClaudePath: "claude"},
			true, "/work/acme/cfg/.claude.json",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			client, claudeJSON, err := testCase.env.LocalClaude()
			if err != nil {
				t.Fatalf("LocalClaude: %v", err)
			}
			if (client.Path != "") != testCase.wantClient || claudeJSON != testCase.wantJSON {
				t.Errorf("client = %v, json = %q; want client %v, json %q",
					client, claudeJSON, testCase.wantClient, testCase.wantJSON)
			}
		})
	}
}

//nolint:paralleltest // t.Setenv bars t.Parallel.
func TestReadEnvironment_SummaryLimit(t *testing.T) {
	testCases := []struct {
		name        string
		raw         string
		want        summarycache.Limit
		wantNotices int
	}{
		{"off", "off", summarycache.LimitOff, 0},
		{"size in MiB", "1", 1 << 20, 0},
		{"unknown falls back to the default with one notice", "on", summarycache.LimitDefault, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PULSARULES_SUMMARY_CACHE", testCase.raw)
			notice := captureStderr(t, func() {
				if got := ReadEnvironment().SummaryLimit; got != testCase.want {
					t.Errorf("SummaryLimit = %d, want %d", got, testCase.want)
				}
			})
			if got := strings.Count(notice, "\n"); got != testCase.wantNotices {
				t.Errorf("stderr = %q, want %d notice lines", notice, testCase.wantNotices)
			}
		})
	}
}
