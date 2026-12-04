package testdoc

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type group []syntax.Comment

func commentGroups(comments []syntax.Comment) []group {
	var groups []group
	for idx := 0; idx < len(comments); {
		// A trailing comment groups only with comments on its own line; a comment on its own
		// line also takes the line right below, the way the Go parser attaches them.
		reach := 0
		if comments[idx].Own {
			reach = 1
		}
		current := group{comments[idx]}
		idx++
		for idx < len(comments) && joins(comments[idx], current[len(current)-1], reach) {
			current = append(current, comments[idx])
			idx++
		}
		groups = append(groups, current)
	}
	return groups
}

func joins(next, prev syntax.Comment, reach int) bool {
	// Code before a comment on a new line ends the group above it.
	if !next.Own {
		return next.Line == prev.EndLine
	}
	return next.Line <= prev.EndLine+reach
}

func docOf(groups []group, fn syntax.Function) (group, bool) {
	for _, candidate := range groups {
		last := candidate[len(candidate)-1]
		if candidate[0].Own && last.EndLine == fn.Line-1 {
			return candidate, true
		}
	}
	return nil, false
}

func (candidate group) inside(fn syntax.Function) bool {
	first, last := candidate[0], candidate[len(candidate)-1]
	opens := first.Line > fn.BodyStart || first.Line == fn.BodyStart && !first.Own
	closes := last.EndLine < fn.BodyEnd || last.EndLine == fn.BodyEnd && last.Own
	return opens && closes
}

func isBlank(text string) bool {
	return lexer.CommentBody(text, lexer.DialectGo.Syntax()) == ""
}

func isDirectiveLine(text string) bool {
	return isBlank(text) || lexer.IsDirectiveLine(lexer.DialectGo, text)
}

func (candidate group) isDirective() bool {
	return !slices.ContainsFunc(candidate, func(comment syntax.Comment) bool {
		return !isDirectiveLine(comment.Text)
	})
}

func (candidate group) proseLines() int {
	total := 0
	for _, comment := range candidate {
		if !isDirectiveLine(comment.Text) {
			total += strings.Count(comment.Text, "\n") + 1
		}
	}
	return total
}

func (candidate group) hint(fallback string) string {
	hasDirective := slices.ContainsFunc(candidate, func(comment syntax.Comment) bool {
		return isDirectiveLine(comment.Text) && !isBlank(comment.Text)
	})
	if hasDirective && candidate.proseLines() > 0 {
		return "delete the prose lines, keep the directive lines"
	}
	return fallback
}

func (candidate group) isOutput() bool {
	for _, comment := range candidate {
		body := strings.ToLower(lexer.CommentBody(comment.Text, lexer.DialectGo.Syntax()))
		if body == "" {
			continue
		}
		return strings.HasPrefix(body, "output:") || strings.HasPrefix(body, "unordered output:")
	}
	return false
}
