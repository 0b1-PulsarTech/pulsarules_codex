package ordertiebreak

import (
	"slices"
	"strings"
)

type orderBy struct {
	line int
	keys [][]token
}

func topOrderBy(tokens []token) (orderBy, bool) {
	start := -1
	for idx := 0; idx+1 < len(tokens); idx++ {
		if tokens[idx].depth == 0 && tokens[idx].is("ORDER") && tokens[idx+1].is("BY") {
			start = idx
		}
	}
	if start < 0 {
		return orderBy{}, false
	}
	order := orderBy{line: tokens[start].line, keys: [][]token{nil}}
	for _, tok := range tokens[start+2:] {
		if tok.depth == 0 && endsOrderBy(tok) {
			break
		}
		if tok.depth == 0 && tok.text == "," {
			order.keys = append(order.keys, nil)
			continue
		}
		order.keys[len(order.keys)-1] = append(order.keys[len(order.keys)-1], tok)
	}
	return order, true
}

func endsOrderBy(tok token) bool {
	if tok.text == ";" {
		return true
	}
	return slices.ContainsFunc([]string{
		"LIMIT", "OFFSET", "FETCH", "FOR", "UNION", "INTERSECT", "EXCEPT", "RETURNING",
	}, tok.is)
}

func keyColumn(key []token) string {
	const qualifiedKeyLen = 3
	key = trimDirection(key)
	if len(key) == 0 {
		return ""
	}
	isBare := len(key) == 1
	isQualified := len(key) == qualifiedKeyLen && key[1].text == "."
	if !isBare && !isQualified {
		return ""
	}
	return columnName(key[len(key)-1])
}

func columnName(tok token) string {
	if !tok.word || (tok.text[0] >= '0' && tok.text[0] <= '9') {
		return ""
	}
	return strings.ToLower(tok.text)
}

func trimDirection(key []token) []token {
	if size := len(key); size >= 2 && key[size-2].is("NULLS") {
		key = key[:size-2]
	}
	if size := len(key); size >= 1 && (key[size-1].is("ASC") || key[size-1].is("DESC")) {
		key = key[:size-1]
	}
	if size := len(key); size >= 2 && key[size-2].is("NULLS") {
		key = key[:size-2]
	}
	return key
}

func hasPair(tokens []token, first, second string) bool {
	for idx := 0; idx+1 < len(tokens); idx++ {
		if tokens[idx].is(first) && tokens[idx+1].is(second) {
			return true
		}
	}
	return false
}

func hasWord(tokens []token, keyword string, depth int) bool {
	for _, tok := range tokens {
		if tok.depth == depth && tok.is(keyword) {
			return true
		}
	}
	return false
}
