package sqlscan

type Lock struct {
	Index      int
	Line       int
	SkipLocked bool
}

func HasLock(tokens []Token) bool {
	return len(Locks(tokens)) > 0
}

func Locks(tokens []Token) []Lock {
	var locks []Lock
	for idx := range tokens {
		if !tokens[idx].Is("FOR") || !isStrength(tokens[idx+1:]) {
			continue
		}
		locks = append(locks, Lock{
			Index: idx, Line: tokens[idx].Line, SkipLocked: skipsLocked(tokens, idx),
		})
	}
	return locks
}

func isStrength(rest []Token) bool {
	for _, strength := range [][]string{
		{"UPDATE"}, {"SHARE"}, {"NO", "KEY", "UPDATE"}, {"KEY", "SHARE"},
	} {
		if startsWith(rest, strength) {
			return true
		}
	}
	return false
}

func startsWith(rest []Token, words []string) bool {
	if len(rest) < len(words) {
		return false
	}
	for idx, word := range words {
		if !rest[idx].Is(word) {
			return false
		}
	}
	return true
}

func skipsLocked(tokens []Token, idx int) bool {
	depth := tokens[idx].Depth
	for next := idx + 1; next+1 < len(tokens); next++ {
		tok := tokens[next]
		if tok.Depth < depth || tok.Text == ";" || tok.Is("FOR") {
			return false
		}
		if tok.Depth == depth && tok.Is("SKIP") && tokens[next+1].Is("LOCKED") {
			return true
		}
	}
	return false
}

func ScopeOf(tokens []Token, idx int) []Token {
	depth := tokens[idx].Depth
	if depth == 0 {
		return tokens
	}
	start := idx
	for start >= 0 && (tokens[start].Text != "(" || tokens[start].Depth != depth-1) {
		start--
	}
	end := idx
	for end < len(tokens) && (tokens[end].Text != ")" || tokens[end].Depth != depth-1) {
		end++
	}
	scope := make([]Token, 0, end-start)
	for _, tok := range tokens[start+1 : end] {
		tok.Depth -= depth
		scope = append(scope, tok)
	}
	return scope
}
