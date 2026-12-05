package commitorder

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	rng        string
	automation pass.Globs
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.GlobList(
			ParamAutomation, "globs of automation and agent files that must come last",
			defaultAutomation(),
			func(cfg *settings, value pass.Globs) { cfg.automation = value },
		),
		pass.Text(
			ParamRange,
			"git range to judge when no --range is given; empty means the unpushed commits",
			"",
			func(cfg *settings, value string) { cfg.rng = value },
		),
	)
}

func isRangeProblem(problem string) bool {
	// A non-text range falls back to the default range and is the config loader's to report.
	return strings.HasPrefix(problem, ParamRange+":")
}

func defaultAutomation() []string {
	return []string{
		".github/workflows/**", "**/.claude/**", "**/.codex/**", "**/.opencode/**",
		"**/CLAUDE.md", "**/AGENTS.md", "**/.mcp.json", "**/opencode.json",
	}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "commits",
		Summary:  "automation or agent files changed before the last commits of a range",
		Severity: "info",
		Schema:   schema(),
	}
}
