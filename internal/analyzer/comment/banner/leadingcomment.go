package banner

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func leadingCommentLine(extension string, src []byte, comments []syntax.Comment) (int, bool) {
	lang := language.ForExtension(extension)
	lines := strings.Split(string(lexer.TrimBOM(src)), "\n")
	var skip func(string) bool
	if isScript(lang.ID) {
		skip = isToolPragma
	}
	if lang.ID == language.Dockerfile {
		skip = isParserDirective
	}
	if lang.ID == language.Python {
		skip = isPythonPragma
	}
	pos, ok := firstContentLine(lines, skip)
	if !ok {
		return 0, false
	}
	if lang.ID == language.JavaScript {
		offset, exempt := annotationBannerLine(lines[pos:])
		if exempt {
			return 0, false
		}
		if offset > 0 {
			return pos + offset + 1, true
		}
	}
	bomLen := len(src) - len(lexer.TrimBOM(src))
	return pos + 1, startsComment(comments, pos+1, bomLen)
}

func isScript(id language.ID) bool {
	return id == language.JavaScript || id == language.TypeScript
}

func startsComment(comments []syntax.Comment, line, bomLen int) bool {
	return slices.ContainsFunc(comments, func(comment syntax.Comment) bool {
		// A byte order mark is invisible, so a comment right after it still starts line 1.
		return comment.Line == line &&
			(comment.Own || line == 1 && bomLen > 0 && comment.Start == bomLen)
	})
}
