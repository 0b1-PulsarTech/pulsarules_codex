package sqlscan

import (
	"slices"
	"testing"
)

func TestSplitQueries(t *testing.T) {
	t.Parallel()

	src := "-- header\n-- name: A :one\nSELECT 1;\n\n-- name: B :many\nSELECT 2;\n"
	got := SplitQueries(src)
	if len(got) != 2 || got[0].Name != "A" || got[0].Line != 2 || got[1].Command != ":many" ||
		got[1].Line != 5 {
		t.Fatalf("queries = %+v", got)
	}
}

func TestTokenize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		src  string
		want []string
	}{
		{"line comment", "a -- b c\nd", []string{"a", "d"}},
		{"block comment", "a /* b\nc */ d", []string{"a", "d"}},
		{"string", "a 'FOR UPDATE' d", []string{"a", "d"}},
		{"escaped quote", "a 'it''s' d", []string{"a", "d"}},
		{"quoted ident", `a "Order" d`, []string{"a", "Order", "d"}},
		{"dollar quote", "a $$ ( ORDER BY ' $$ d", []string{"a", "d"}},
		{"tagged dollar quote", "a $fn$ ( $$ ORDER BY $fn$ d", []string{"a", "d"}},
		{"escape string", `a E'it\'s (ORDER BY' d`, []string{"a", "E", "d"}},
		{"plain string keeps backslash literal", `a 'x\' d 'y'`, []string{"a", "d"}},
		{"parameter is not a dollar quote", "a = $1 d", []string{"a", "=", "$", "1", "d"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, tok := range Tokenize(testCase.src, 1) {
				got = append(got, tok.Text)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("tokens = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestTopOrderBy(t *testing.T) {
	t.Parallel()

	tokens := Tokenize(
		"SELECT * FROM t WHERE x IN (SELECT x FROM u ORDER BY z)\nORDER BY a DESC, t.id LIMIT 3",
		1,
	)
	order, ok := TopOrderBy(tokens)
	if !ok || order.Line != 2 || len(order.Keys) != 2 {
		t.Fatalf("order = %+v ok=%v", order, ok)
	}
	if KeyColumn(order.Keys[0]) != "a" || KeyColumn(order.Keys[1]) != "id" {
		t.Fatalf("keys = %+v", order.Keys)
	}
}

func TestHasLock(t *testing.T) {
	t.Parallel()

	if !HasLock(Tokenize("SELECT 1 FOR NO KEY UPDATE", 1)) {
		t.Fatal("lock not found")
	}
	if HasLock(Tokenize("SELECT 'FOR UPDATE' -- FOR SHARE", 1)) {
		t.Fatal("lock found in a string or comment")
	}
}
