package markdownlink

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/markdown"
)

func withoutComments(src string) string {
	const opening, closing = "<!--", "-->"
	code := markdown.CodeIn(".md", src)
	var kept strings.Builder
	for at := 0; ; {
		found := strings.Index(src[at:], opening)
		if found < 0 {
			kept.WriteString(src[at:])
			return kept.String()
		}
		start := at + found
		inside, _, isClosed := strings.Cut(src[start+len(opening):], closing)
		if !isClosed || code.Possible(start) {
			kept.WriteString(src[at : start+len(opening)])
			at = start + len(opening)
			continue
		}
		kept.WriteString(src[at:start])
		// The line breaks stay, so a finding after the comment still names its own line.
		kept.WriteString(strings.Repeat("\n", strings.Count(inside, "\n")))
		at = start + len(opening) + len(inside) + len(closing)
	}
}
