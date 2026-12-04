package syntax

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func ScanComments(ext string, src []byte) []Comment {
	text := string(src)
	spans := language.ScanComments(ext, text)
	if len(spans) == 0 {
		return nil
	}
	spec := language.ForExtension(ext).Comments
	blocks := blockOpeners(spec)
	heredoc := heredocLines(text, spec)
	comments := make([]Comment, 0, len(spans))
	line, from, lineStart := 1, 0, 0
	for _, span := range spans {
		gap := text[from:span.Start]
		line += strings.Count(gap, "\n")
		if idx := strings.LastIndex(gap, "\n"); idx >= 0 {
			lineStart = from + idx + 1
		}
		from = span.Start
		if heredoc[line] {
			continue
		}
		body := text[span.Start:span.End]
		first, _, _ := strings.Cut(body, "\n")
		comments = append(comments, Comment{
			Line:      line,
			EndLine:   line + strings.Count(body, "\n"),
			Start:     span.Start,
			End:       span.End,
			Text:      body,
			Kind:      kindOf(body, blocks),
			Own:       strings.TrimSpace(text[lineStart:span.Start]) == "",
			Directive: lexer.IsMachineReadCommentLine(first),
		})
	}
	return comments
}

func heredocLines(text string, spec lexer.CommentSyntax) map[int]bool {
	if len(spec.Heredocs) == 0 {
		return nil
	}
	// The literal scanner ignores heredocs, so the line scanner marks the data lines.
	scanner := lexer.NewCommentScanner(spec)
	inside := map[int]bool{}
	for idx, line := range strings.Split(text, "\n") {
		inside[idx+1] = scanner.InHeredoc()
		scanner.IsCommentLine(line)
	}
	return inside
}

func blockOpeners(spec lexer.CommentSyntax) []string {
	anyBlocks := lexer.AnyCommentSyntax().Blocks
	openers := make([]string, 0, len(spec.Blocks)+len(anyBlocks))
	for _, delim := range slices.Concat(spec.Blocks, anyBlocks) {
		openers = append(openers, delim.Open)
	}
	return openers
}

func kindOf(body string, blocks []string) CommentKind {
	for _, opener := range blocks {
		if strings.HasPrefix(body, opener) {
			return CommentBlock
		}
	}
	return CommentLine
}
