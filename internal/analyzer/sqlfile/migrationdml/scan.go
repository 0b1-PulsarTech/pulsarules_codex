package migrationdml

import "strings"

type statement struct {
	keyword string
	line    int
	covered bool
}

type marker struct {
	line   int
	reason string
}

type result struct {
	statements []statement
	markers    []marker
}

type scanner struct {
	src        string
	pos        int
	line       int
	atStart    bool
	codeSeen   bool
	fileSeeded bool
	seeded     bool
	out        result
}

func scan(src string) result {
	state := &scanner{src: src, line: 1, atStart: true}
	for state.pos < len(src) {
		state.step()
	}
	return state.out
}

func (state *scanner) step() {
	if state.skipLiteral() {
		return
	}
	char := state.src[state.pos]
	switch {
	case char == ';':
		state.atStart, state.seeded = true, false
		state.codeSeen = true
		state.pos++
	case isWordByte(char):
		state.word()
	default:
		state.other(char)
	}
}

func (state *scanner) skipLiteral() bool {
	char := state.src[state.pos]
	rest := state.src[state.pos:]
	switch {
	case strings.HasPrefix(rest, "--"):
		state.lineComment()
	case strings.HasPrefix(rest, "/*"):
		state.skipTo("*/", 2)
	case char == '\'' || char == '"':
		state.quoted(char)
	case char == '$' && dollarTag(rest) != "":
		tag := dollarTag(rest)
		state.skipTo(tag, len(tag))
		state.markCode()
	default:
		return false
	}
	return true
}

func (state *scanner) other(char byte) {
	if char == '\n' {
		state.line++
	} else if char != ' ' && char != '\t' && char != '\r' {
		state.markCode()
	}
	state.pos++
}

func (state *scanner) markCode() {
	state.atStart, state.codeSeen = false, true
}

func (state *scanner) word() {
	end := state.pos
	for end < len(state.src) && isWordByte(state.src[end]) {
		end++
	}
	keyword := strings.ToUpper(state.src[state.pos:end])
	if state.atStart && isDML(keyword) {
		state.out.statements = append(state.out.statements, statement{
			keyword: keyword, line: state.line, covered: state.seeded || state.fileSeeded,
		})
	}
	state.markCode()
	state.pos = end
}

func (state *scanner) lineComment() {
	end := strings.IndexByte(state.src[state.pos:], '\n')
	if end < 0 {
		end = len(state.src) - state.pos
	}
	body := state.src[state.pos+2 : state.pos+end]
	state.pos += end
	reason, ok := parseMarker(body)
	if !ok {
		return
	}
	state.out.markers = append(state.out.markers, marker{line: state.line, reason: reason})
	if reason == "" {
		return
	}
	state.fileSeeded = state.fileSeeded || !state.codeSeen
	state.seeded = state.seeded || state.atStart
}

func (state *scanner) skipTo(closer string, opener int) {
	from := state.pos + opener
	end := len(state.src)
	if idx := strings.Index(state.src[from:], closer); idx >= 0 {
		end = from + idx + len(closer)
	}
	state.advance(end)
}

func (state *scanner) quoted(quote byte) {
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
		idx++
		break
	}
	state.advance(idx)
	state.markCode()
}

func (state *scanner) advance(end int) {
	state.line += strings.Count(state.src[state.pos:end], "\n")
	state.pos = end
}
