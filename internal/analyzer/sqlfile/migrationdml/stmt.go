package migrationdml

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/sqlscan"
)

type stmtMode int

const (
	modeNone stmtMode = iota
	modeWith
	modeExplain
	modeCopy
)

type stmtState struct {
	lead       string
	mode       stmtMode
	depth      int
	afterParen bool
	afterClose bool
	flagged    bool
}

func (state *scanner) other(char byte) {
	switch char {
	case '\n':
		state.line++
	case ' ', '\t', '\r':
	case '(':
		state.markCode()
		state.stmt.depth++
		state.stmt.afterParen = true
	case ')':
		state.markCode()
		state.stmt.depth = max(state.stmt.depth-1, 0)
		state.stmt.afterClose = state.stmt.depth == 0
	default:
		state.markCode()
	}
	state.pos++
}

func (state *scanner) markCode() {
	state.atStart, state.codeSeen = false, true
	state.stmt.afterParen, state.stmt.afterClose = false, false
}

func (state *scanner) word() {
	end := state.pos
	for end < len(state.src) && sqlscan.IsWordByte(state.src[end]) {
		end++
	}
	keyword := strings.ToUpper(state.src[state.pos:end])
	state.classify(keyword)
	state.markCode()
	if state.plpgsql && isBlockOpener(keyword) {
		state.atStart = true
	}
	state.pos = end
}

func (state *scanner) classify(keyword string) {
	if state.atStart {
		state.stmt.lead = keyword
		state.lead(keyword)
		return
	}
	switch state.stmt.mode {
	case modeExplain:
		state.explained(keyword)
	case modeCopy:
		if state.stmt.depth == 0 && keyword == "FROM" {
			state.flag("COPY")
		}
	case modeWith:
		state.withList(keyword)
	}
}

func (state *scanner) explained(keyword string) {
	if state.stmt.depth == 0 && !isExplainOption(keyword) {
		state.lead(keyword)
	}
}

func (state *scanner) withList(keyword string) {
	stmt := &state.stmt
	switch {
	case stmt.afterParen:
		state.flag(keyword)
	case stmt.afterClose && keyword != "AS":
		state.flag(keyword)
		stmt.mode = modeNone
	}
}

func (state *scanner) lead(keyword string) {
	state.stmt.mode = modeNone
	switch keyword {
	case "WITH":
		state.stmt.mode = modeWith
	case "EXPLAIN":
		state.stmt.mode = modeExplain
	case "COPY":
		state.stmt.mode = modeCopy
	default:
		state.flag(keyword)
	}
}

func (state *scanner) flag(keyword string) {
	if state.stmt.flagged || (!isDML(keyword) && keyword != "COPY") {
		return
	}
	state.stmt.flagged = true
	state.out.statements = append(state.out.statements, statement{
		keyword: keyword, line: state.line, covered: state.seeded || state.fileSeeded,
	})
}

func (state *scanner) dollarBody(tag string) {
	from := state.pos + len(tag)
	idx := strings.Index(state.src[from:], tag)
	if idx < 0 || state.stmt.lead != "DO" {
		state.skipTo(tag, len(tag))
		state.markCode()
		return
	}
	sub := &scanner{
		src: state.src[from : from+idx], line: state.line, atStart: true, codeSeen: true,
		fileSeeded: state.fileSeeded, seeded: state.seeded, plpgsql: true,
	}
	for sub.pos < len(sub.src) {
		sub.step()
	}
	state.out.statements = append(state.out.statements, sub.out.statements...)
	state.out.markers = append(state.out.markers, sub.out.markers...)
	state.advance(from + idx + len(tag))
	state.markCode()
}
