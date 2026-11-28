package message

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordmatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/commitmsg"
)

func validateToolMention(
	msg commitmsg.Message, terms wordmatch.Matcher, reporters ruleReporters,
) []finding.Finding {
	// A merge subject names a branch, and an attribution trailer is already reported once.
	if terms.Empty() || msg.Kind == commitmsg.Merge || msg.ToolTrailer() != "" {
		return nil
	}
	term, found := terms.Find(msg.Raw)
	if !found {
		return nil
	}
	return []finding.Finding{reporters[ruleToolMention].NewWithSuggestion(
		fmt.Sprintf("commit message references the tool %q", term),
		"describe the change, not the tool that helped make it",
	)}
}
