package tssyntax

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/numbers"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

func summarizeMarkup(summary *syntax.File, text string) {
	lines := tsparse.NewLines(text)
	for _, fragment := range sfc.Fragments(text) {
		body := text[fragment.Start:fragment.End]
		line := lines.Of(fragment.Start)
		found := numbers.InAttribute(body, line)
		if fragment.Kind == sfc.Expression {
			found = numbers.InExpression(body, line)
		}
		for _, number := range found {
			number.Attr = fragment.Attr
			summary.Numbers = append(summary.Numbers, number)
		}
	}
}
