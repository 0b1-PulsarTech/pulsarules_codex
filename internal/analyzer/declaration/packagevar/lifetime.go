package packagevar

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type lifetimeMarker struct {
	line   int
	reason string
}

func findLifetimeMarker(
	comments []syntax.Comment, spec lexer.CommentSyntax, declLine int,
) (lifetimeMarker, bool) {
	for _, comment := range comments {
		// A line-above marker counts only when its line carries no code.
		isAbove := comment.Own && comment.EndLine == declLine-1
		isTrailing := !comment.Own && comment.Line == declLine
		if !isAbove && !isTrailing {
			continue
		}
		token, ok := lexer.PulsarulesMarker(lexer.CommentBody(comment.Text, spec))
		if !ok {
			continue
		}
		if reason, isMarker := strings.CutPrefix(token, lexer.MarkerProcessLifetime); isMarker {
			return lifetimeMarker{line: comment.Line, reason: strings.TrimSpace(reason)}, true
		}
	}
	return lifetimeMarker{}, false
}
