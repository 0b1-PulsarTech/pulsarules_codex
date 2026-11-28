package buildtag

import (
	"go/build/constraint"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func headerExpr(src string) (expr constraint.Expr, line int) {
	var legacy []constraint.Expr
	var blocks blockSkipper
	for idx, raw := range strings.Split(string(lexer.TrimBOM([]byte(src))), "\n") {
		text := blocks.strip(strings.TrimSpace(raw))
		switch {
		case blocks.isOpen || text == "":
		case constraint.IsGoBuild(text):
			return parsed(text), idx + 1
		case constraint.IsPlusBuild(text):
			if len(legacy) == 0 {
				line = idx + 1
			}
			legacy = append(legacy, parsed(text))
		case strings.HasPrefix(text, "//"):
		default:
			return andAll(legacy), line
		}
	}
	return andAll(legacy), line
}

type blockSkipper struct{ isOpen bool }

func (skipper *blockSkipper) strip(text string) string {
	if skipper.isOpen {
		_, after, closed := strings.Cut(text, "*/")
		text, skipper.isOpen = strings.TrimSpace(after), !closed
	}
	for !skipper.isOpen && strings.HasPrefix(text, "/*") {
		_, after, closed := strings.Cut(text[2:], "*/")
		text, skipper.isOpen = strings.TrimSpace(after), !closed
	}
	return text
}

func parsed(text string) constraint.Expr {
	expr, err := constraint.Parse(text)
	if err != nil {
		return nil
	}
	return expr
}

func andAll(exprs []constraint.Expr) constraint.Expr {
	var all constraint.Expr
	for _, expr := range exprs {
		switch {
		case expr == nil:
			return nil
		case all == nil:
			all = expr
		default:
			all = &constraint.AndExpr{X: all, Y: expr}
		}
	}
	return all
}
