package lexcomments

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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

func dialects() map[language.ID]lexer.Dialect {
	return map[language.ID]lexer.Dialect{
		language.Go:     lexer.DialectGo,
		language.Python: lexer.DialectPython,
	}
}

func DialectOf(lang language.ID) lexer.Dialect {
	if dialect, ok := dialects()[lang]; ok {
		return dialect
	}
	return lexer.DialectTS
}

func isBlank(text string, dialect lexer.Dialect) bool {
	return lexer.CommentBody(text, dialect.Syntax()) == ""
}

func isDirectiveLine(text string, dialect lexer.Dialect) bool {
	return isBlank(text, dialect) || lexer.IsDirectiveLine(dialect, text)
}

func (candidate Group) IsDirective(dialect lexer.Dialect) bool {
	return !slices.ContainsFunc(candidate, func(comment syntax.Comment) bool {
		return !isDirectiveLine(comment.Text, dialect)
	})
}

func (candidate Group) IsReasonedDirective(dialect lexer.Dialect) bool {
	// Only Go carries its reason inside the directive; elsewhere nolint-reason demands the line above.
	if dialect == lexer.DialectGo || len(candidate) != 2 {
		return false
	}
	reason, directive := candidate[0], candidate[1]
	return reason.Own && reason.EndLine == reason.Line && !isDirectiveLine(reason.Text, dialect) &&
		isDirectiveLine(directive.Text, dialect) && !isBlank(directive.Text, dialect)
}

func (candidate Group) IsSimplification() bool {
	return lexer.IsSimplificationMarker(candidate[0].Text, lexer.AnyCommentSyntax())
}

func (candidate Group) ProseLines(dialect lexer.Dialect) int {
	total := 0
	for _, comment := range candidate {
		if !isDirectiveLine(comment.Text, dialect) {
			total += strings.Count(comment.Text, "\n") + 1
		}
	}
	return total
}

func (candidate Group) Hint(dialect lexer.Dialect, fallback string) string {
	hasDirective := slices.ContainsFunc(candidate, func(comment syntax.Comment) bool {
		return isDirectiveLine(comment.Text, dialect) && !isBlank(comment.Text, dialect)
	})
	if hasDirective && candidate.ProseLines(dialect) > 0 {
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
