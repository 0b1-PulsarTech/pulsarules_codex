package sqlscan

import "slices"

func EqualityColumns(scope []Token) []string {
	where := whereClause(scope)
	if slices.ContainsFunc(where, func(tok Token) bool { return tok.Depth == 0 && tok.Is("OR") }) {
		return nil
	}
	var columns []string
	for _, conjunct := range splitAnd(where) {
		if column := paramEquality(conjunct); column != "" {
			columns = append(columns, column)
		}
	}
	return columns
}

func LimitsToOne(scope []Token) bool {
	for idx := 0; idx+1 < len(scope); idx++ {
		if scope[idx].Depth == 0 && scope[idx].Is("LIMIT") && scope[idx+1].Text == "1" {
			return true
		}
	}
	return false
}

func whereClause(scope []Token) []Token {
	start := slices.IndexFunc(
		scope,
		func(tok Token) bool { return tok.Depth == 0 && tok.Is("WHERE") },
	)
	if start < 0 {
		return nil
	}
	rest := scope[start+1:]
	end := slices.IndexFunc(rest, func(tok Token) bool { return tok.Depth == 0 && endsWhere(tok) })
	if end < 0 {
		return rest
	}
	return rest[:end]
}

func endsWhere(tok Token) bool {
	return endsOrderBy(tok) || tok.Is("ORDER") || tok.Is("GROUP") || tok.Is("HAVING") ||
		tok.Is("WINDOW")
}

func splitAnd(where []Token) [][]Token {
	parts := [][]Token{nil}
	for _, tok := range where {
		if tok.Depth == 0 && tok.Is("AND") {
			parts = append(parts, nil)
			continue
		}
		parts[len(parts)-1] = append(parts[len(parts)-1], tok)
	}
	return parts
}

func paramEquality(conjunct []Token) string {
	eq := slices.IndexFunc(
		conjunct,
		func(tok Token) bool { return tok.Depth == 0 && tok.Text == "=" },
	)
	if eq < 0 || !singleValue(conjunct[eq+1:]) {
		return ""
	}
	return KeyColumn(conjunct[:eq])
}

func singleValue(rhs []Token) bool {
	if len(rhs) == 0 {
		return true
	}
	first := rhs[0]
	if first.Text == "$" || first.Text == "@" || first.Text == "(" {
		return true
	}
	return first.Word && !first.Is("ANY") && !first.Is("ALL") && !first.Is("SOME") &&
		(first.Text == "sqlc" || first.Text[0] >= '0' && first.Text[0] <= '9')
}
