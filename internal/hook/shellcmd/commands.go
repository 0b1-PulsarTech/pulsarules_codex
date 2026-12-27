package shellcmd

import (
	"strings"
	"unicode"
)

type Command struct {
	Words []string
	// Redirects holds the unquoted redirect operators, kept out of Words with their targets.
	Redirects []Redirect
	// Inputs holds the commands of each `<(...)`, which stays in Words as `<()`.
	Inputs []Command
	// Piped marks a command that reads the output of the one before it.
	Piped bool
	// Opens and Closes count the subshells that start before and end after this command.
	Opens, Closes int
}

type scanner struct {
	commands  []Command
	words     []string
	redirects []Redirect
	inputs    []Command
	word      strings.Builder
	started   bool
	quoted    bool
	quote     rune
	piped     bool
	pending   []heredoc
	doubt     bool
	operator  string
	depth     nesting
}

// simplification: understands quotes, backslash escapes, heredoc bodies and the separators only;
// no expansion. An unfinished heredoc returns no commands. Upgrade path: a full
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
		scan.quote, scan.started, scan.quoted = char, true, true
	case '\\':
		return scan.escape(runes, idx)
	case '<':
		return scan.angle(runes, idx)
	case '(', ')':
		scan.parenthesis(char)
	case '#':
		return scan.comment(runes, idx)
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
		scan.quoted = true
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
	case char == '>':
		return scan.redirect(runes, idx, "")
	case char == '&' && idx+1 < len(runes) && runes[idx+1] == '>':
		scan.endWord()
		return 1 + scan.redirect(runes, idx+1, "&")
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
	switch {
	case !scan.started:
	case scan.operator != "":
		target := Redirect{Op: scan.operator, Target: scan.word.String()}
		scan.redirects = append(scan.redirects, target)
		scan.operator = ""
	default:
		scan.words = append(scan.words, scan.word.String())
	}
	scan.word.Reset()
	scan.started, scan.quoted = false, false
}

func (scan *scanner) endCommand() {
	scan.endWord()
	scan.quote, scan.operator = 0, ""
	if len(scan.words) > 0 || len(scan.redirects) > 0 {
		scan.commands = append(scan.commands, Command{
			Words: scan.words, Redirects: scan.redirects, Inputs: scan.inputs,
			Piped: scan.piped, Opens: scan.depth.opens, Closes: scan.depth.closes,
		})
		scan.depth.opens, scan.depth.closes = 0, 0
		scan.words, scan.redirects, scan.inputs, scan.piped = nil, nil, nil, false
	}
}
