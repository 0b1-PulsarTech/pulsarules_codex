package shellcmd

import (
	"slices"
	"strings"
	"unicode"
)

type heredoc struct {
	delim string
	strip bool
}

func startsHeredoc(runes []rune, idx int) bool {
	if idx+1 >= len(runes) || runes[idx] != '<' || runes[idx+1] != '<' {
		return false
	}
	if idx > 0 && runes[idx-1] == '<' {
		return false
	}
	return idx+2 >= len(runes) || runes[idx+2] != '<'
}

func readHeredoc(runes []rune, idx int) (heredoc, bool) {
	var hd heredoc
	if idx < len(runes) && runes[idx] == '-' {
		hd.strip = true
		idx++
	}
	for idx < len(runes) && (runes[idx] == ' ' || runes[idx] == '\t') {
		idx++
	}
	hd.delim = readDelimiter(runes[idx:])
	return hd, hd.delim != ""
}

func readDelimiter(runes []rune) string {
	var delim strings.Builder
	for idx := 0; idx < len(runes); idx++ {
		char := runes[idx]
		switch {
		case char == '\'' || char == '"':
			rest := runes[idx+1:]
			end := slices.Index(rest, char)
			if end < 0 {
				end = len(rest)
			}
			delim.WriteString(string(rest[:end]))
			idx += end + 1
		case char == '\\' && idx+1 < len(runes):
			idx++
			delim.WriteRune(runes[idx])
		case unicode.IsSpace(char) || strings.ContainsRune(";|&<>()", char):
			return delim.String()
		default:
			delim.WriteRune(char)
		}
	}
	return delim.String()
}

func (hd heredoc) skip(runes []rune, from int) (int, bool) {
	for from < len(runes) {
		end := from
		for end < len(runes) && runes[end] != '\n' {
			end++
		}
		line := strings.TrimSuffix(string(runes[from:end]), "\r")
		if hd.strip {
			line = strings.TrimLeft(line, "\t")
		}
		if line == hd.delim {
			return end, true
		}
		from = end + 1
	}
	return 0, false
}

func (scan *scanner) angle(runes []rune, idx int) int {
	if end, isInput := substitutionEnd(runes, idx); isInput {
		scan.substitute(string(runes[idx+2 : end]))
		return end - idx
	}
	if !startsHeredoc(runes, idx) {
		return scan.redirect(runes, idx, "")
	}
	scan.add('<')
	scan.add('<')
	if hd, ok := readHeredoc(runes, idx+2); ok {
		scan.pending = append(scan.pending, hd)
	}
	return 1
}
