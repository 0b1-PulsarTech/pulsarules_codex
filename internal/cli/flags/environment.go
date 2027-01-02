package flags

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/summarycache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/profile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claudelocal"
)

type Environment struct {
	Home          string
	ConfigDir     string
	CodexHome     string
	XDGConfigHome string
	// ClaudePath is empty when the claude command is not on PATH, so no local scope is written.
	ClaudePath    string
	ProjectDir    string
	SkillsDir     string
	MCPConfig     string
	TrackerServer string
	LogPath       string
	LogLevel      string
	HookDialect   string
	HookProfile   profile.Name
	// Overlays is the raw comma-separated PULSARULES_OVERLAYS value.
	Overlays string
	// Linter forces the Go lint runner; auto lets the project config decide.
	Linter golangcilint.Selection
	// SummaryLimit caps the parsed-source cache on disk; zero turns it off.
	SummaryLimit summarycache.Limit
	// UserConfigDir is empty when the platform has none, which means no user layer.
	UserConfigDir string
}

func ReadEnvironment() Environment {
	// An unresolvable home stays empty; a global scope reports it where it is needed.
	home, _ := os.UserHomeDir()
	// An unresolvable directory is not an error: the user layer is simply absent.
	userConfigDir, _ := os.UserConfigDir()
	// A missing command is the normal case on a machine without Claude Code.
	claudePath, _ := exec.LookPath("claude")
	return Environment{
		ClaudePath:    claudePath,
		Home:          home,
		ConfigDir:     os.Getenv("CLAUDE_CONFIG_DIR"),
		CodexHome:     os.Getenv("CODEX_HOME"),
		XDGConfigHome: os.Getenv("XDG_CONFIG_HOME"),
		ProjectDir:    os.Getenv("PULSARULES_PROJECT_DIR"),
		SkillsDir:     os.Getenv("PULSARULES_SKILLS_DIR"),
		MCPConfig:     os.Getenv("PULSARULES_MCP_CONFIG"),
		TrackerServer: os.Getenv("PULSARULES_TRACKER_SERVER"),
		LogPath:       os.Getenv("PULSARULES_LOG_PATH"),
		LogLevel:      os.Getenv("PULSARULES_LOG_LEVEL"),
		HookDialect:   readHookDialect(),
		HookProfile:   readHookProfile(),
		Overlays:      os.Getenv("PULSARULES_OVERLAYS"),
		Linter:        readLinter(),
		SummaryLimit:  readSummaryLimit(),
		UserConfigDir: userConfigDir,
	}
}

func (env Environment) LocalClaude() (client claudelocal.Exec, claudeJSON string, err error) {
	claudeJSON, err = UserClaudeJSON(Scope{Home: env.Home, ConfigDir: env.ConfigDir})
	if err != nil {
		return claudelocal.Exec{}, "", fmt.Errorf("locate claude json: %w", err)
	}
	client = claudelocal.Exec{Path: env.ClaudePath, Home: env.Home, ConfigDir: env.ConfigDir}
	return client, claudeJSON, nil
}

func readHookDialect() string {
	raw := os.Getenv("PULSARULES_HOOK_DIALECT")
	name := strings.ToLower(strings.TrimSpace(raw))
	switch name {
	case "", dialect.Claude, dialect.Codex, dialect.Antigravity, dialect.Opencode:
		return name
	default:
		_, _ = fmt.Fprintln(
			os.Stderr,
			"pulsarules_cli: unknown PULSARULES_HOOK_DIALECT, using claude",
		)
		return dialect.Claude
	}
}

func readHookProfile() profile.Name {
	name, known := profile.Parse(strings.TrimSpace(os.Getenv("PULSARULES_HOOK_PROFILE")))
	if !known {
		_, _ = fmt.Fprintln(
			os.Stderr,
			"pulsarules_cli: unknown PULSARULES_HOOK_PROFILE, using the full profile",
		)
	}
	return name
}

func readLinter() golangcilint.Selection {
	runner, known := golangcilint.ParseRunner(os.Getenv("PULSARULES_LINTER"))
	if !known {
		_, _ = fmt.Fprintln(
			os.Stderr,
			"pulsarules_cli: unknown PULSARULES_LINTER, want auto, vxc or golangci; using auto",
		)
	}
	return golangcilint.Selection{
		Runner:  runner,
		VXCPath: strings.TrimSpace(os.Getenv("PULSARULES_VXC")),
	}
}

func readSummaryLimit() summarycache.Limit {
	limit, known := summarycache.ParseLimit(os.Getenv("PULSARULES_SUMMARY_CACHE"))
	if !known {
		_, _ = fmt.Fprintln(
			os.Stderr,
			"pulsarules_cli: unknown PULSARULES_SUMMARY_CACHE, want off or a size in MiB; using 512",
		)
	}
	return limit
}
