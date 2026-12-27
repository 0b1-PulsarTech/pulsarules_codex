package shellcmd

func WithInputs(commands []Command) []Command {
	var all []Command
	for _, cmd := range commands {
		all = append(append(all, cmd), WithInputs(cmd.Inputs)...)
	}
	return all
}

func (scan *scanner) substitute(command string) {
	scan.word.WriteString("<()")
	scan.started = true
	scan.inputs = append(scan.inputs, Commands(command)...)
}

func substitutionEnd(runes []rune, idx int) (end int, isInput bool) {
	if idx+1 >= len(runes) || runes[idx+1] != '(' {
		return 0, false
	}
	depth := 0
	var quote rune
	for at := idx + 1; at < len(runes); at++ {
		char := runes[at]
		switch {
		case char == '\\' && quote != '\'':
			at++
		case quote != 0:
			if char == quote {
				quote = 0
			}
		case char == '\'' || char == '"':
			quote = char
		case char == '(':
			depth++
		case char == ')':
			depth--
		}
		if depth == 0 {
			return at, true
		}
	}
	return 0, false
}
