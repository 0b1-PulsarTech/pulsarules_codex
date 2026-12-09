package sqlsyntax

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/sqlscan"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func statements(src string) []syntax.Statement {
	headers := sqlscan.SplitQueries(src)
	var (
		out     []syntax.Statement
		pending []sqlscan.Token
		segment int
	)
	flush := func() {
		if len(pending) > 0 {
			out = append(out, statementOf(pending, queryName(headers, segment)))
		}
		pending = nil
	}
	for _, tok := range sqlscan.Tokenize(src, 1) {
		// A sqlc header starts a new query even when the previous one has no semicolon.
		if next := headersBefore(headers, tok.Line); next != segment {
			flush()
			segment = next
		}
		if tok.Text == ";" && !tok.Word {
			flush()
			continue
		}
		pending = append(pending, tok)
	}
	flush()
	return out
}

func headersBefore(headers []sqlscan.Query, line int) int {
	count := 0
	for _, header := range headers {
		if header.Line < line {
			count++
		}
	}
	return count
}

func queryName(headers []sqlscan.Query, segment int) string {
	if segment == 0 {
		return ""
	}
	return headers[segment-1].Name
}

func statementOf(tokens []sqlscan.Token, query string) syntax.Statement {
	stmt := syntax.Statement{Query: query, Line: tokens[0].Line}
	main := mainVerb(tokens)
	if !tokens[main].Word {
		return stmt
	}
	stmt.Kind = kindOf(tokens, main)
	if anchor := anchorFor(stmt.Kind); anchor != "" {
		stmt.Table = tableAfter(tokens, main, anchor)
	}
	return stmt
}

func mainVerb(tokens []sqlscan.Token) int {
	if !tokens[0].Is("WITH") {
		return 0
	}
	base := tokens[0].Depth
	for idx, tok := range tokens {
		if tok.Depth != base {
			continue
		}
		if slices.ContainsFunc([]string{"SELECT", "INSERT", "UPDATE", "DELETE", "MERGE"}, tok.Is) {
			return idx
		}
	}
	return 0
}

func kindOf(tokens []sqlscan.Token, main int) syntax.StatementKind {
	verb := strings.ToUpper(tokens[main].Text)
	if verb != "CREATE" && verb != "ALTER" && verb != "DROP" {
		return syntax.StatementKind(verb)
	}
	for _, tok := range tokens[main+1:] {
		if tok.Word && !isModifier(tok) {
			return syntax.StatementKind(verb + " " + strings.ToUpper(tok.Text))
		}
	}
	return syntax.StatementKind(verb)
}

func isModifier(tok sqlscan.Token) bool {
	return slices.ContainsFunc([]string{
		"OR", "REPLACE", "UNIQUE", "TEMP", "TEMPORARY", "UNLOGGED", "GLOBAL", "LOCAL",
		"MATERIALIZED", "RECURSIVE",
	}, tok.Is)
}

func anchorFor(kind syntax.StatementKind) string {
	switch kind {
	case syntax.StmtCreateTable, "ALTER TABLE", "DROP TABLE":
		return "TABLE"
	case "CREATE INDEX", "CREATE TRIGGER":
		return "ON"
	case "INSERT", "MERGE":
		return "INTO"
	case "DELETE", "SELECT":
		return "FROM"
	case "UPDATE", "TRUNCATE", "COPY":
		return string(kind)
	default:
		return ""
	}
}

func tableAfter(tokens []sqlscan.Token, main int, anchor string) string {
	base := tokens[main].Depth
	for idx := main; idx < len(tokens); idx++ {
		if tokens[idx].Depth == base && tokens[idx].Is(anchor) {
			return nameAt(tokens[idx+1:])
		}
	}
	return ""
}

func nameAt(tokens []sqlscan.Token) string {
	var parts []string
	wantPart, ticked := true, false
	for _, tok := range tokens {
		switch {
		case tok.Text == "`" && !tok.Word:
			ticked = !ticked
			continue
		case tok.Word && len(parts) == 0 && isSkippedWord(tok):
			continue
		case tok.Word && wantPart:
			parts, wantPart = append(parts, identName(tok, ticked)), false
		case tok.Text == "." && !wantPart:
			wantPart = true
		default:
			return strings.Join(parts, ".")
		}
	}
	return strings.Join(parts, ".")
}

func identName(tok sqlscan.Token, ticked bool) string {
	if tok.Quoted || ticked {
		return tok.Text
	}
	return strings.ToLower(tok.Text)
}

func isSkippedWord(tok sqlscan.Token) bool {
	return tok.Is("IF") || tok.Is("NOT") || tok.Is("EXISTS") || tok.Is("ONLY") || tok.Is("TABLE")
}
