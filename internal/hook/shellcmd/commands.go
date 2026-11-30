package shellcmd

import (
	"strings"
	"unicode"
)

type Command struct {
	Words []string
	// Piped marks a command that reads the output of the one before it.
	Piped bool
}

type scanner struct {
	commands []Command
	words    []string
	word     strings.Builder
	started  bool
	quote    rune
	piped    bool
	pending  []heredoc
	doubt    bool
}

// simplification: understands quotes, backslash escapes, heredoc bodies and the separators only;
// no expansion or subshell. An unfinished heredoc returns no commands. Upgrade path: a full
// shell parser.
func Commands(command string) []Command {
	var scan scanner
	runes := []rune(command)
	for idx := 0; idx < len(runes); idx++ {
		idx += scan.feed(runes, idx)
	}
	scan.endCommand()
	if scan.doubt {
		return nil
	}
	return scan.commands
}

func (scan *scanner) feed(runes []rune, idx int) int {
	if scan.quote != 0 {
		return scan.inQuote(runes, idx)
	}
	char := runes[idx]
	switch char {
	case '\'', '"':
		scan.quote, scan.started = char, true
	case '\\':
		return scan.escape(runes, idx)
	case '<':
		return scan.angle(runes, idx)
	default:
		return scan.separator(runes, idx)
	}
	return 0
}

func (scan *scanner) escape(runes []rune, idx int) int {
	if idx+1 >= len(runes) {
		scan.add(runes[idx])
		return 0
	}
	if runes[idx+1] != '\n' {
		scan.add(runes[idx+1])
	}
	return 1
}

func (scan *scanner) angle(runes []rune, idx int) int {
	if !startsHeredoc(runes, idx) {
		scan.add('<')
		return 0
	}
	scan.add('<')
	scan.add('<')
	if hd, ok := readHeredoc(runes, idx+2); ok {
		scan.pending = append(scan.pending, hd)
	}
	return 1
}

func (scan *scanner) newline(runes []rune, idx int) int {
	scan.endCommand()
	end := idx
	for _, hd := range scan.pending {
		next, ok := hd.skip(runes, end+1)
		if !ok {
			scan.doubt = true
			break
		}
		end = next
	}
	scan.pending = nil
	return end - idx
}

func (scan *scanner) separator(runes []rune, idx int) int {
	char := runes[idx]
	doubled := idx+1 < len(runes) && runes[idx+1] == char
	switch {
	case char == '\n':
		return scan.newline(runes, idx)
	case char == ';':
		scan.endCommand()
	case (char == '&' || char == '|') && doubled:
		scan.endCommand()
		return 1
	case char == '|':
		scan.endCommand()
		scan.piped = true
	case unicode.IsSpace(char):
		scan.endWord()
	default:
		scan.add(char)
	}
	return 0
}

func (scan *scanner) inQuote(runes []rune, idx int) int {
	char := runes[idx]
	switch {
	case char == scan.quote:
		scan.quote = 0
	case char == '\\' && scan.quote == '"' && idx+1 < len(runes) && runes[idx+1] == '\n':
		return 1
	case char == '\\' && scan.quote == '"' && idx+1 < len(runes) &&
		(runes[idx+1] == '"' || runes[idx+1] == '\\'):
		scan.add(runes[idx+1])
		return 1
	default:
		scan.add(char)
	}
	return 0
}

func (scan *scanner) add(char rune) {
	scan.word.WriteRune(char)
	scan.started = true
}

func (scan *scanner) endWord() {
	if scan.started {
		scan.words = append(scan.words, scan.word.String())
	}
	scan.word.Reset()
	scan.started = false
}

func (scan *scanner) endCommand() {
	scan.endWord()
	scan.quote = 0
	if len(scan.words) > 0 {
		scan.commands = append(scan.commands, Command{Words: scan.words, Piped: scan.piped})
		scan.words, scan.piped = nil, false
	}
}
