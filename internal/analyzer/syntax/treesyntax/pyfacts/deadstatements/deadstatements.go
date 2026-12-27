package deadstatements

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func Leaving(kind string) (syntax.Exit, bool) {
	switch kind {
	case "return_statement":
		return syntax.Exit{Kind: syntax.ExitReturn, Token: "return"}, true
	case "raise_statement":
		return syntax.Exit{Kind: syntax.ExitPanic, Token: "raise"}, true
	case "break_statement":
		return syntax.Exit{Kind: syntax.ExitBranch, Token: "break"}, true
	case "continue_statement":
		return syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"}, true
	}
	return syntax.Exit{}, false
}

func Yields(node *ts.Node, lang *ts.Language) bool {
	switch node.Type(lang) {
	case "yield":
		return true
	case "function_definition", "lambda":
		return false
	}
	for idx := range node.NamedChildCount() {
		if Yields(node.NamedChild(idx), lang) {
			return true
		}
	}
	return false
}
