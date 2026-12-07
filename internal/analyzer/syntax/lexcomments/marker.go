package lexcomments

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type Marker struct {
	Line   int
	Reason string
}

func MarkerAt(
	comments []syntax.Comment, spec lexer.CommentSyntax, name string, line int,
) (Marker, bool) {
	for _, comment := range comments {
		// A line-above marker counts only when its line carries no code.
		isAbove := comment.Own && comment.EndLine == line-1
		isTrailing := !comment.Own && comment.Line == line
		if !isAbove && !isTrailing {
			continue
		}
		token, ok := lexer.PulsarulesMarker(lexer.CommentBody(comment.Text, spec))
		if !ok {
			continue
		}
		if reason, isMarker := strings.CutPrefix(token, name); isMarker {
			return Marker{Line: comment.Line, Reason: strings.TrimSpace(reason)}, true
		}
	}
	return Marker{}, false
}
