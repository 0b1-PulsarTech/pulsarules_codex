package sqlscan

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"

func IsWordByte(char byte) bool {
	return char == '_' || ascii.IsDigit(char) ||
		(char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z')
}

func DollarTag(rest string) string {
	end := 1
	for end < len(rest) && IsWordByte(rest[end]) && (end > 1 || !ascii.IsDigit(rest[end])) {
		end++
	}
	if end < len(rest) && rest[end] == '$' {
		return rest[:end+1]
	}
	return ""
}

func QuotedEnd(src string, pos int, quote byte) int {
	idx := pos + 1
	escapes := quote == '\'' && isEscapeString(src, pos)
	for idx < len(src) {
		if escapes && src[idx] == '\\' {
			idx += 2
			continue
		}
		if src[idx] != quote {
			idx++
			continue
		}
		if idx+1 < len(src) && src[idx+1] == quote {
			idx += 2
			continue
		}
		return idx + 1
	}
	return len(src)
}

func isEscapeString(src string, pos int) bool {
	prefix := pos - 1
	if prefix < 0 || (src[prefix] != 'E' && src[prefix] != 'e') {
		return false
	}
	return prefix == 0 || !IsWordByte(src[prefix-1])
}
