package posture

import (
	"path/filepath"
	"strings"
)

func (read reader) antigravity(dir string, intent Intent) Step {
	rules := filepath.Join(dir, "config", "rules")
	var found []source
	if intent == IntentWrite {
		found = read.sources(
			filepath.Join(dir, "GEMINI.md"), filepath.Join(dir, "AGENTS.md"),
			filepath.Join(dir, "config", "GEMINI.md"), filepath.Join(dir, "config", "AGENTS.md"),
		)
		others, _ := filepath.Glob(filepath.Join(rules, "*.md"))
		for _, rule := range read.sources(others...) {
			// Any other trigger, or none, leaves the rule out of the session.
			if strings.Contains(frontmatter(rule.content), "\ntrigger: always_on\n") {
				found = append(found, rule)
			}
		}
	}
	return read.own(HostAntigravity, filepath.Join(rules, ownName), found, intent)
}
