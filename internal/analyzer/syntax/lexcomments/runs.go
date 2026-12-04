package lexcomments

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type Line struct {
	No   int
	Text string
	Skip bool
}

type collector struct {
	runs    [][]Line
	current []Line
}

func (coll *collector) flush() {
	if len(coll.current) > 0 {
		coll.runs = append(coll.runs, coll.current)
		coll.current = nil
	}
}

func Runs(comments []syntax.Comment) [][]Line {
	var coll collector
	counted := 0
	for _, comment := range comments {
		first := comment.Line
		switch {
		case comment.Own:
		case comment.Line == counted:
			first++
			reopenSharedLine(coll.current, comment)
		default:
			coll.flush()
			continue
		}
		if first > counted+1 {
			coll.flush()
		}
		coll.current = append(coll.current, linesOf(comment, first)...)
		counted = comment.EndLine
	}
	coll.flush()
	return coll.runs
}

func reopenSharedLine(current []Line, comment syntax.Comment) {
	texts := strings.Split(comment.Text, "\n")
	if len(current) == 0 || len(texts) == 1 || lexer.ExemptHeaderSpan(texts) != 0 {
		return
	}
	// A hand block opened after a closed directive makes the shared line count.
	current[len(current)-1].Skip = false
}

func linesOf(comment syntax.Comment, first int) []Line {
	texts := strings.Split(comment.Text, "\n")
	whole := comment.Own && len(texts) > 1 && lexer.ExemptHeaderSpan(texts) == len(texts)
	lines := make([]Line, 0, len(texts))
	for offset, text := range texts {
		if comment.Line+offset < first {
			continue
		}
		lines = append(lines, Line{
			No:   comment.Line + offset,
			Text: text,
			Skip: whole || lexer.IsMachineReadCommentLine(text),
		})
	}
	return lines
}
