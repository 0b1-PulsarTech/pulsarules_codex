package validate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func patternExamples(idx *knowledge.Index) []string {
	var problems []string
	for _, pattern := range idx.Patterns {
		if hasCodeExample(idx.Body(knowledge.KindPattern, pattern.ID)) {
			continue
		}
		problems = append(problems, fmt.Sprintf(
			"patterns %q has no closed language-tagged fenced code example; add an example",
			pattern.ID,
		))
	}
	return problems
}

func hasCodeExample(body string) bool {
	// Comments go first: neither renders, so a fence inside one is no example.
	body = stripBetween(body, "{{/*", "*/}}")
	body = stripBetween(body, "<!--", "-->")
	var open fenceState
	for line := range strings.SplitSeq(body, "\n") {
		if open.active {
			if open.consume(line) {
				return true
			}
			continue
		}
		open = openFence(line)
	}
	return false
}

func stripBetween(text, start, end string) string {
	var out strings.Builder
	for {
		before, rest, found := strings.Cut(text, start)
		out.WriteString(before)
		if !found {
			return out.String()
		}
		_, after, closed := strings.Cut(rest, end)
		if !closed {
			return out.String()
		}
		text = after
	}
}

const maxFenceIndent = 3

type fenceState struct {
	active     bool
	char       byte
	size       int
	tagged     bool
	hasContent bool
}

func openFence(line string) fenceState {
	trimmed := strings.TrimLeft(line, " ")
	indented := len(line)-len(trimmed) > maxFenceIndent
	if indented || trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return fenceState{}
	}
	char := trimmed[0]
	rest := strings.TrimLeft(trimmed, string(char))
	size := len(trimmed) - len(rest)
	if size < len("```") || (char == '`' && strings.Contains(rest, "`")) {
		return fenceState{}
	}
	tag := strings.ToLower(strings.TrimSpace(rest))
	tag, _, _ = strings.Cut(tag, " ")
	notCode := []string{"", "text", "txt", "plain"}
	return fenceState{active: true, char: char, size: size, tagged: !slices.Contains(notCode, tag)}
}

func (state *fenceState) consume(line string) bool {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) <= maxFenceIndent && trimmed != "" && trimmed[0] == state.char {
		rest := strings.TrimLeft(trimmed, string(state.char))
		if len(trimmed)-len(rest) >= state.size && strings.TrimSpace(rest) == "" {
			counts := state.tagged && state.hasContent
			*state = fenceState{}
			return counts
		}
	}
	if strings.TrimSpace(line) != "" {
		state.hasContent = true
	}
	return false
}
