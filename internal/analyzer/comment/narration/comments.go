package narration

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type part struct {
	row  int
	text string
}

func commentParts(text string, spec lexer.CommentSyntax) []part {
	for _, block := range spec.Blocks {
		if rest, found := strings.CutPrefix(text, block.Open); found {
			return blockParts(rest, block.Close)
		}
	}
	for _, prefix := range spec.Line {
		if rest, found := strings.CutPrefix(text, prefix); found {
			return []part{{text: rest}}
		}
	}
	return nil
}

func blockParts(rest, closer string) []part {
	var parts []part
	lines := strings.Split(rest, "\n")
	for row, text := range lines {
		// An empty line of a block comment says nothing, so it leaves a gap in the block.
		if text == "" {
			continue
		}
		if row == len(lines)-1 {
			text = strings.TrimSuffix(text, closer)
		}
		parts = append(parts, part{row: row, text: text})
	}
	return parts
}
