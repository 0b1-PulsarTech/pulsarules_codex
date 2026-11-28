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
	plpgsql    bool
	stmt       stmtState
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
		state.stmt = stmtState{}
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
		state.dollarBody(dollarTag(rest))
	default:
		return false
	}
	return true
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
	escapes := quote == '\'' && state.escapeString()
	for idx < len(state.src) {
		if escapes && state.src[idx] == '\\' {
			idx += 2
			continue
		}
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
	state.advance(min(idx, len(state.src)))
	state.markCode()
}

func (state *scanner) advance(end int) {
	state.line += strings.Count(state.src[state.pos:end], "\n")
	state.pos = end
}

func (state *scanner) escapeString() bool {
	prefix := state.pos - 1
	if prefix < 0 || (state.src[prefix] != 'E' && state.src[prefix] != 'e') {
		return false
	}
	return prefix == 0 || !isWordByte(state.src[prefix-1])
}
