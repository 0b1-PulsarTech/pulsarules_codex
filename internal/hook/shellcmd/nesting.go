package shellcmd

import "slices"

type nesting struct {
	subshells int
	// parens counts the open parentheses that belong to a word, such as `$(` or an array.
	parens int
	// opens and closes belong to the command being read.
	opens, closes int
}

type Scopes[State any] struct{ saved []State }

func (scopes *Scopes[State]) Open(cmd Command, current State) {
	for range cmd.Opens {
		scopes.saved = append(scopes.saved, current)
	}
}

func (scopes *Scopes[State]) Close(cmd Command, current State) State {
	for range min(cmd.Closes, len(scopes.saved)) {
		last := len(scopes.saved) - 1
		current, scopes.saved = scopes.saved[last], scopes.saved[:last]
	}
	return current
}

func (scan *scanner) parenthesis(char rune) {
	switch {
	case char == '(' && scan.startsCommand():
		scan.depth.subshells++
		scan.depth.opens++
	case char == '(':
		scan.depth.parens++
		scan.add(char)
	case scan.depth.parens > 0:
		scan.depth.parens--
		scan.add(char)
	case scan.depth.subshells > 0:
		// Only a redirect or a separator may follow, so the last command keeps the redirect.
		scan.depth.subshells--
		scan.endWord()
		scan.closeSubshell()
	default:
		scan.add(char)
	}
}

func (scan *scanner) closeSubshell() {
	last := len(scan.commands) - 1
	if len(scan.words) > 0 || len(scan.redirects) > 0 || last < 0 {
		scan.depth.closes++
		return
	}
	// In `(a; )` the command before the separator is the last one inside.
	scan.commands[last].Closes++
}

func (scan *scanner) startsCommand() bool {
	return !scan.started && scan.operator == "" && !slices.ContainsFunc(
		scan.words, func(word string) bool { return !isLeadKeyword(word) },
	)
}

func (scan *scanner) comment(runes []rune, idx int) int {
	if scan.started {
		scan.add(runes[idx])
		return 0
	}
	rest := runes[idx+1:]
	if end := slices.Index(rest, '\n'); end >= 0 {
		return end
	}
	return len(rest)
}
