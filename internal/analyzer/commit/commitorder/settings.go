package commitorder

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func globsOr(params pass.ParamSet, key string, fallback []string) (pass.Globs, []string) {
	return pass.ParamSet{key: params.Strings(key, fallback)}.Globs(key)
}

func defaultAutomation() []string {
	return []string{
		".github/workflows/**", "**/.claude/**", "**/.codex/**", "**/.opencode/**",
		"**/CLAUDE.md", "**/AGENTS.md", "**/.mcp.json", "**/opencode.json",
	}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "commits", Params: []string{ParamAutomation, ParamRange}}
}
