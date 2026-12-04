package lexcomments

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type Group []syntax.Comment

func Groups(comments []syntax.Comment) []Group {
	var groups []Group
	for idx := 0; idx < len(comments); {
		// A trailing comment groups only with comments on its own line; a comment on its own
		// line also takes the line right below, the way the Go parser attaches them.
		reach := 0
		if comments[idx].Own {
			reach = 1
		}
		current := Group{comments[idx]}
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

func DocOf(groups []Group, fn syntax.Function) (Group, bool) {
	for _, candidate := range groups {
		last := candidate[len(candidate)-1]
		if candidate[0].Own && last.EndLine == fn.Line-1 {
			return candidate, true
		}
	}
	return nil, false
}

func (candidate Group) Inside(fn syntax.Function) bool {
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

func (candidate Group) IsDirective() bool {
	return !slices.ContainsFunc(candidate, func(comment syntax.Comment) bool {
		return !isDirectiveLine(comment.Text)
	})
}

func (candidate Group) IsSimplification() bool {
	return lexer.IsSimplificationMarker(candidate[0].Text, lexer.AnyCommentSyntax())
}

func (candidate Group) ProseLines() int {
	total := 0
	for _, comment := range candidate {
		if !isDirectiveLine(comment.Text) {
			total += strings.Count(comment.Text, "\n") + 1
		}
	}
	return total
}

func (candidate Group) Hint(fallback string) string {
	hasDirective := slices.ContainsFunc(candidate, func(comment syntax.Comment) bool {
		return isDirectiveLine(comment.Text) && !isBlank(comment.Text)
	})
	if hasDirective && candidate.ProseLines() > 0 {
		return "delete the prose lines, keep the directive lines"
	}
	return fallback
}

func (candidate Group) IsOutput() bool {
	for _, comment := range candidate {
		body := strings.ToLower(lexer.CommentBody(comment.Text, lexer.DialectGo.Syntax()))
		if body == "" {
			continue
		}
		return strings.HasPrefix(body, "output:") || strings.HasPrefix(body, "unordered output:")
	}
	return false
}
