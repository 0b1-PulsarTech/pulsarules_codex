package ordertiebreak

import "strings"

type token struct {
	text  string
	line  int
	depth int
	word  bool
}

func (tok token) is(keyword string) bool {
	return tok.word && strings.EqualFold(tok.text, keyword)
}

type lexer struct {
	src    string
	pos    int
	line   int
	depth  int
	tokens []token
}

func tokenize(src string, firstLine int) []token {
	state := &lexer{src: src, line: firstLine}
	for state.pos < len(src) {
		state.step()
	}
	return state.tokens
}

func (state *lexer) step() {
	rest := state.src[state.pos:]
	char := rest[0]
	switch {
	case char == '\n':
		state.line++
		state.pos++
	case char == ' ' || char == '\t' || char == '\r':
		state.pos++
	case strings.HasPrefix(rest, "--"):
		state.skipTo("\n", 0)
	case strings.HasPrefix(rest, "/*"):
		state.skipTo("*/", 2)
	case char == '\'':
		state.skipQuoted('\'')
	case char == '"':
		state.quotedIdent()
	case isWordByte(char):
		state.word()
	default:
		state.punct(char)
	}
}

func (state *lexer) skipTo(closer string, opener int) {
	from := state.pos + opener
	end := len(state.src)
	if idx := strings.Index(state.src[from:], closer); idx >= 0 {
		end = from + idx
		if closer != "\n" {
			end += len(closer)
		}
	}
	state.line += strings.Count(state.src[state.pos:end], "\n")
	state.pos = end
}

func (state *lexer) quotedEnd(quote byte) int {
	idx := state.pos + 1
	for idx < len(state.src) {
		if state.src[idx] != quote {
			idx++
			continue
		}
		if idx+1 < len(state.src) && state.src[idx+1] == quote {
			idx += 2
			continue
		}
		return idx + 1
	}
	return len(state.src)
}

func (state *lexer) skipQuoted(quote byte) {
	end := state.quotedEnd(quote)
	state.line += strings.Count(state.src[state.pos:end], "\n")
	state.pos = end
}

func (state *lexer) quotedIdent() {
	end := state.quotedEnd('"')
	name := strings.Trim(state.src[state.pos:end], `"`)
	state.add(token{text: name, word: true})
	state.pos = end
}

func (state *lexer) word() {
	end := state.pos
	for end < len(state.src) && isWordByte(state.src[end]) {
		end++
	}
	state.add(token{text: state.src[state.pos:end], word: true})
	state.pos = end
}

func (state *lexer) punct(char byte) {
	if char == ')' && state.depth > 0 {
		state.depth--
	}
	state.add(token{text: string(char)})
	if char == '(' {
		state.depth++
	}
	state.pos++
}

func (state *lexer) add(tok token) {
	tok.line, tok.depth = state.line, state.depth
	state.tokens = append(state.tokens, tok)
}

func isWordByte(char byte) bool {
	return char == '_' ||
		(char >= '0' && char <= '9') ||
		(char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z')
}
