package tlsverify

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func waiver() lexcomments.Waiver {
	return lexcomments.Waiver{
		Marker: lexer.MarkerUnverifiedTLS,
		Twins:  []string{"gosec", "G402", "S501", "S323"},
	}
}
