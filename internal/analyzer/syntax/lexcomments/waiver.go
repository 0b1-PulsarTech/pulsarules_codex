package lexcomments

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type Waiver struct {
	Marker string
	// Twins are the linter names that read the same defect.
	Twins []string
}

func (waiver Waiver) At(
	file *syntax.File, spec lexer.CommentSyntax, line int,
) (Marker, bool) {
	if found, isMarked := MarkerAt(file.Comments, spec, waiver.Marker, line); isMarked {
		return found, true
	}
	for _, comment := range file.Comments {
		if !reaches(file, comment, line) {
			continue
		}
		names, reason := suppression(comment.Text)
		if reason != "" && slices.ContainsFunc(names, waiver.isTwin) {
			return Marker{Line: comment.Line, Reason: reason}, true
		}
	}
	return Marker{}, false
}

func (waiver Waiver) isTwin(name string) bool { return slices.Contains(waiver.Twins, name) }

func reaches(file *syntax.File, comment syntax.Comment, line int) bool {
	if comment.Own && comment.EndLine == line-1 || !comment.Own && comment.Line == line {
		return true
	}
	// A directive above a statement covers all its lines, and only the reader knows where it ends.
	return comment.Own && slices.ContainsFunc(file.Waivers, func(reach syntax.Waiver) bool {
		return reach.Line <= comment.Line && comment.Line < line && line <= reach.EndLine
	})
}

type directive struct {
	open     string
	isLead   bool
	reasoned []string
}

func directives() []directive {
	return []directive{
		{open: "//nolint:", isLead: true, reasoned: []string{"//"}},
		{open: "#nosec ", reasoned: []string{"--", ":"}},
		{open: "# noqa:", reasoned: []string{"#"}},
		{open: "#noqa:", reasoned: []string{"#"}},
	}
}

func suppression(text string) (names []string, reason string) {
	for _, known := range directives() {
		before, rest, isFound := strings.Cut(text, known.open)
		if !isFound || known.isLead && before != "" {
			continue
		}
		list := rest
		for _, separator := range known.reasoned {
			if head, tail, hasReason := strings.Cut(rest, separator); hasReason {
				list, reason = head, strings.TrimSpace(tail)
				break
			}
		}
		return strings.FieldsFunc(list, func(char rune) bool {
			return char == ',' || char == ' ' || char == '\t'
		}), reason
	}
	return nil, ""
}
