package gitexclude

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/textline"
)

func blockEntries(content string) []string {
	var entries []string
	inside := false
	for line := range strings.SplitSeq(content, "\n") {
		switch textline.TrimCR(line) {
		case excludeBegin:
			inside = true
		case excludeEnd:
			inside = false
		default:
			if entry := textline.TrimCR(line); inside && entry != "" {
				entries = append(entries, entry)
			}
		}
	}
	return entries
}

func mergeEntries(old, fresh []string) []string {
	var merged []string
	seen := map[string]bool{}
	for _, entry := range slices.Concat(old, fresh) {
		if !seen[entry] {
			seen[entry] = true
			merged = append(merged, entry)
		}
	}
	return merged
}

func stripBlocks(content string) (out []string, at int) {
	// The block stays where it is; extra copies from a hand edit or an old run are dropped.
	at = -1
	inside := false
	for line := range strings.SplitSeq(content, "\n") {
		switch textline.TrimCR(line) {
		case excludeBegin:
			inside = true
			if at < 0 {
				at = len(out)
			}
		case excludeEnd:
			inside = false
		default:
			if !inside {
				out = append(out, line)
			}
		}
	}
	return out, at
}

func rewriteBlock(content string, entries []string) string {
	out, at := stripBlocks(content)
	if at < 0 {
		at = len(out)
		for at > 0 && out[at-1] == "" {
			at--
		}
		out = out[:at]
	}
	if len(entries) > 0 {
		block := append(append([]string{excludeBegin}, entries...), excludeEnd)
		out = append(out[:at], append(block, out[at:]...)...)
	}
	next := strings.TrimRight(strings.Join(out, "\n"), "\n")
	if next != "" {
		next += "\n"
	}
	return next
}
