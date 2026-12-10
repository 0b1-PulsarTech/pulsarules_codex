package agentcheck

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const returnHeading = "## Return contract"

func returnStatuses() []string {
	return []string{"PASS", "ISSUES", "BLOCKED"}
}

func returnStatus(agent knowledge.Subagent, body string) []string {
	if !strings.Contains(body, returnHeading) {
		return nil
	}
	section := returnSection(body)
	for _, word := range returnStatuses() {
		if !strings.Contains(section, word) {
			return []string{fmt.Sprintf(
				"subagent %q return contract must name the statuses PASS, ISSUES and BLOCKED",
				agent.ID,
			)}
		}
	}
	return nil
}

func returnSection(body string) string {
	_, after, found := strings.Cut(body, returnHeading)
	if !found {
		return ""
	}
	section, _, _ := strings.Cut(after, "\n## ")
	return section
}
