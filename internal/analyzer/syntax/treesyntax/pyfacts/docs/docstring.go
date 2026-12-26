package docs

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func (run *walk) docstring(node *ts.Node) *ts.Node {
	const kindBlock = "block"
	body := node.ChildByFieldName(fieldBody, run.lang)
	if body == nil || body.Type(run.lang) != kindBlock {
		return nil
	}
	return run.firstString(body)
}

func (run *walk) firstString(body *ts.Node) *ts.Node {
	const kindComment = "comment"
	for idx := range body.NamedChildCount() {
		stmt := body.NamedChild(idx)
		if stmt.Type(run.lang) == kindComment {
			continue
		}
		return run.stringOf(stmt)
	}
	return nil
}

func (run *walk) stringOf(stmt *ts.Node) *ts.Node {
	const (
		kindExpression = "expression_statement"
		kindString     = "string"
	)
	if stmt.Type(run.lang) == kindExpression && stmt.NamedChildCount() == 1 {
		stmt = stmt.NamedChild(0)
	}
	if stmt.Type(run.lang) != kindString {
		return nil
	}
	return stmt
}

func isExempt(body string) bool {
	const (
		deprecated    = "Deprecated"
		directive     = ".. deprecated::"
		maxDeprecated = 3
	)
	lines := strings.Split(body, "\n")
	for idx := range lines {
		lines[idx] = strings.TrimSpace(lines[idx])
	}
	lines = trimBlankEdges(lines)
	if len(lines) == 0 || strings.HasPrefix(lines[0], lexer.SimplificationMarker) {
		return true
	}
	if strings.HasPrefix(lines[0], directive) {
		return len(lines) <= maxDeprecated
	}
	isShort := len(lines) <= maxDeprecated && !slices.Contains(lines, "")
	return strings.HasPrefix(lines[0], deprecated) && isShort
}

func unquote(literal string) (string, bool) {
	text := strings.TrimLeft(literal, "rRuU")
	if len(literal)-len(text) > 1 || text == "" || (text[0] != '"' && text[0] != '\'') {
		return "", false
	}
	const tripleLen = 3
	quote := strings.Repeat(text[:1], tripleLen)
	if len(text) >= 2*tripleLen && strings.HasPrefix(text, quote) &&
		strings.HasSuffix(text, quote) {
		return text[tripleLen : len(text)-tripleLen], true
	}
	if len(text) < 2 {
		return "", false
	}
	return text[1 : len(text)-1], true
}

func trimBlankEdges(lines []string) []string {
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
