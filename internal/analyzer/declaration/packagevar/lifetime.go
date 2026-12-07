package packagevar

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func findLifetimeMarker(
	comments []syntax.Comment, spec lexer.CommentSyntax, declLine int,
) (lexcomments.Marker, bool) {
	return lexcomments.MarkerAt(comments, spec, lexer.MarkerProcessLifetime, declLine)
}
