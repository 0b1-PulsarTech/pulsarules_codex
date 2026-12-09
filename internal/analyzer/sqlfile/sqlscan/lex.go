package sqlscan

import "strings"

type Token struct {
	Text   string
	Line   int
	Depth  int
	Word   bool
	Quoted bool
}

func (tok Token) Is(keyword string) bool {
	return tok.Word && strings.EqualFold(tok.Text, keyword)
}

type lexer struct {
	src    string
	pos    int
	line   int
	depth  int
	tokens []Token
}

func Tokenize(src string, firstLine int) []Token {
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
	case char == '$' && DollarTag(rest) != "":
		state.skipTo(DollarTag(rest), len(DollarTag(rest)))
	case IsWordByte(char):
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

func (state *lexer) skipQuoted(quote byte) {
	end := QuotedEnd(state.src, state.pos, quote)
	state.line += strings.Count(state.src[state.pos:end], "\n")
	state.pos = end
}

func (state *lexer) quotedIdent() {
	end := QuotedEnd(state.src, state.pos, '"')
	name := strings.Trim(state.src[state.pos:end], `"`)
	state.add(Token{Text: name, Word: true, Quoted: true})
	state.pos = end
}

func (state *lexer) word() {
	end := state.pos
	for end < len(state.src) && IsWordByte(state.src[end]) {
		end++
	}
	state.add(Token{Text: state.src[state.pos:end], Word: true})
	state.pos = end
}

func (state *lexer) punct(char byte) {
	if char == ')' && state.depth > 0 {
		state.depth--
	}
	state.add(Token{Text: string(char)})
	if char == '(' {
		state.depth++
	}
	state.pos++
}

func (state *lexer) add(tok Token) {
	tok.Line, tok.Depth = state.line, state.depth
	state.tokens = append(state.tokens, tok)
}
