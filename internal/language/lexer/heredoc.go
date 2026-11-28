package lexer

import "strings"

type heredocMarker struct {
	id       string
	indented bool
}

func (scan *CommentScanner) inHeredoc(line string) bool {
	if len(scan.heredocs) == 0 {
		return false
	}
	if scan.heredocs[0].closes(line, scan.syntax) {
		scan.heredocs = scan.heredocs[1:]
	}
	return true
}

func (marker heredocMarker) closes(line string, syntax CommentSyntax) bool {
	line = strings.TrimRight(line, "\r")
	switch {
	case syntax.HeredocLoose:
		return strings.TrimSpace(line) == marker.id
	case marker.indented:
		return strings.TrimLeft(line, "\t") == marker.id
	}
	return line == marker.id
}

func heredocIDs(rest string, syntax CommentSyntax) []heredocMarker {
	var markers []heredocMarker
	var quote byte
	for at := 0; at < len(rest); at++ {
		char := rest[at]
		switch {
		case quote != 0:
			if char == quote {
				quote = 0
			}
		case char == '"' || char == '\'':
			quote = char
		case startsLine(rest, at, syntax):
			return markers
		default:
			marker, size := heredocOrBlock(rest, at, syntax)
			if marker.id != "" {
				markers = append(markers, marker)
			}
			at += max(size-1, 0)
		}
	}
	return markers
}

func heredocOrBlock(rest string, at int, syntax CommentSyntax) (heredocMarker, int) {
	// A block comment spans bytes with no marker; otherwise a heredoc opener may start here.
	if skip := skipBlock(rest[at:], syntax); skip > 0 {
		return heredocMarker{}, skip
	}
	return heredocAt(rest, at, syntax)
}

func skipBlock(rest string, syntax CommentSyntax) int {
	// Spans a block comment opening here, to its closer or the line's end.
	for _, block := range syntax.Blocks {
		if !strings.HasPrefix(rest, block.Open) {
			continue
		}
		if end := strings.Index(rest[len(block.Open):], block.Close); end >= 0 {
			return len(block.Open) + end + len(block.Close)
		}
		return len(rest)
	}
	return 0
}

func startsLine(rest string, at int, syntax CommentSyntax) bool {
	if at > 0 && rest[at-1] != ' ' && rest[at-1] != '\t' {
		return false
	}
	for _, prefix := range syntax.Line {
		if strings.HasPrefix(rest[at:], prefix) {
			return true
		}
	}
	return false
}

func heredocAt(rest string, at int, syntax CommentSyntax) (marker heredocMarker, size int) {
	// "<<<" is a here-string and "1<<N" or "$((a<<b))" a shift, none of them a heredoc.
	if at > 0 && (rest[at-1] == '<' || rest[at-1] == ')' || isWordByte(rest[at-1])) {
		return heredocMarker{}, 0
	}
	for _, opener := range syntax.Heredocs {
		after, ok := strings.CutPrefix(rest[at:], opener)
		if !ok || strings.HasPrefix(after, "<") {
			continue
		}
		id, used := heredocName(after)
		if used == 0 {
			return heredocMarker{}, 0
		}
		return heredocMarker{id: id, indented: opener == "<<-"}, len(opener) + used
	}
	return heredocMarker{}, 0
}

func heredocName(after string) (id string, used int) {
	// used counts the bytes spanned, quotes included; zero means no marker.
	if after == "" || (after[0] != '"' && after[0] != '\'') {
		id = idPrefix(after)
		return id, len(id)
	}
	id = idPrefix(after[1:])
	if id == "" || len(after) == len(id)+1 || after[len(id)+1] != after[0] {
		return "", 0
	}
	return id, len(id) + 2
}

func idPrefix(text string) string {
	end := 0
	for end < len(text) && isIDByte(text[end], end) {
		end++
	}
	return text[:end]
}

func isWordByte(char byte) bool {
	return isIDByte(char, 1) && char != '-'
}

func isIDByte(char byte, at int) bool {
	letter := char == '_' || (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
	return letter || (at > 0 && (char == '-' || (char >= '0' && char <= '9')))
}
