package sqlscan

import (
	"slices"
	"strings"
)

type OrderBy struct {
	Line int
	Keys [][]Token
}

func TopOrderBy(tokens []Token) (OrderBy, bool) {
	start := -1
	for idx := 0; idx+1 < len(tokens); idx++ {
		if tokens[idx].Depth == 0 && tokens[idx].Is("ORDER") && tokens[idx+1].Is("BY") {
			start = idx
		}
	}
	if start < 0 {
		return OrderBy{}, false
	}
	order := OrderBy{Line: tokens[start].Line, Keys: [][]Token{nil}}
	for _, tok := range tokens[start+2:] {
		if tok.Depth == 0 && endsOrderBy(tok) {
			break
		}
		if tok.Depth == 0 && tok.Text == "," {
			order.Keys = append(order.Keys, nil)
			continue
		}
		order.Keys[len(order.Keys)-1] = append(order.Keys[len(order.Keys)-1], tok)
	}
	return order, true
}

func endsOrderBy(tok Token) bool {
	if tok.Text == ";" {
		return true
	}
	return slices.ContainsFunc([]string{
		"LIMIT", "OFFSET", "FETCH", "FOR", "UNION", "INTERSECT", "EXCEPT", "RETURNING",
	}, tok.Is)
}

func KeyColumn(key []Token) string {
	const qualifiedKeyLen = 3
	key = trimDirection(key)
	if len(key) == 0 {
		return ""
	}
	isBare := len(key) == 1
	isQualified := len(key) == qualifiedKeyLen && key[1].Text == "."
	if !isBare && !isQualified {
		return ""
	}
	return columnName(key[len(key)-1])
}

func columnName(tok Token) string {
	if !tok.Word || (tok.Text[0] >= '0' && tok.Text[0] <= '9') {
		return ""
	}
	return strings.ToLower(tok.Text)
}

func trimDirection(key []Token) []Token {
	if size := len(key); size >= 2 && key[size-2].Is("NULLS") {
		key = key[:size-2]
	}
	if size := len(key); size >= 1 && (key[size-1].Is("ASC") || key[size-1].Is("DESC")) {
		key = key[:size-1]
	}
	if size := len(key); size >= 2 && key[size-2].Is("NULLS") {
		key = key[:size-2]
	}
	return key
}

func HasPair(tokens []Token, first, second string) bool {
	for idx := 0; idx+1 < len(tokens); idx++ {
		if tokens[idx].Is(first) && tokens[idx+1].Is(second) {
			return true
		}
	}
	return false
}

func HasWord(tokens []Token, keyword string, depth int) bool {
	for _, tok := range tokens {
		if tok.Depth == depth && tok.Is(keyword) {
			return true
		}
	}
	return false
}
