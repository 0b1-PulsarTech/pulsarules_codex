package narration

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func segmentsOf(comments []syntax.Comment, spec lexer.CommentSyntax) []segment {
	var segments []segment
	for _, comment := range comments {
		for _, part := range commentParts(comment.Text, spec) {
			segments = append(segments, segment{line: comment.Line + part.row, text: part.text})
		}
	}
	return segments
}
