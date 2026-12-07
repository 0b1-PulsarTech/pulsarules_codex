package sqlscan

import (
	"slices"
	"testing"
)

func TestLocks(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		src  string
		want []bool
	}{
		{"for update", "SELECT 1 FOR UPDATE", []bool{false}},
		{"no key update skip locked", "SELECT 1 FOR NO KEY UPDATE SKIP LOCKED", []bool{true}},
		{"key share nowait", "SELECT 1 FOR KEY SHARE NOWAIT", []bool{false}},
		{"two locks", "SELECT 1 FOR UPDATE OF a SKIP LOCKED FOR SHARE OF b", []bool{true, false}},
		{"fetch for is not a lock", "SELECT 1 FOR ORDINALITY", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []bool
			for _, lock := range Locks(Tokenize(testCase.src, 1)) {
				got = append(got, lock.SkipLocked)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("skip flags = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestScopeOf(t *testing.T) {
	t.Parallel()

	tokens := Tokenize("WITH c AS (SELECT id FROM t WHERE x = $1 FOR UPDATE) SELECT 1 FROM c", 1)
	locks := Locks(tokens)
	if len(locks) != 1 {
		t.Fatalf("locks = %+v", locks)
	}
	scope := ScopeOf(tokens, locks[0].Index)
	if scope[0].Text != "SELECT" || scope[len(scope)-1].Text != "UPDATE" || scope[0].Depth != 0 {
		t.Fatalf("scope = %+v", scope)
	}
}

func TestEqualityColumns(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		src  string
		want []string
	}{
		{"bare param", "SELECT 1 FROM t WHERE id = $1", []string{"id"}},
		{
			"qualified sqlc arg",
			"SELECT 1 FROM t WHERE t.id = sqlc.arg(id) AND b = @b",
			[]string{"id", "b"},
		},
		{"scalar subquery", "SELECT 1 FROM t WHERE id = (SELECT x FROM u LIMIT 1)", []string{"id"}},
		{"any is not one value", "SELECT 1 FROM t WHERE id = ANY($1)", nil},
		{"in list", "SELECT 1 FROM t WHERE id IN (1, 2)", nil},
		{"or voids the key", "SELECT 1 FROM t WHERE id = $1 OR id = $2", nil},
		{"range", "SELECT 1 FROM t WHERE id >= $1", nil},
		{"stops at order by", "SELECT 1 FROM t WHERE a < $1 ORDER BY id = $2", nil},
		{"no where", "SELECT 1 FROM t", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := EqualityColumns(Tokenize(testCase.src, 1))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("columns = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestLimitsToOne(t *testing.T) {
	t.Parallel()

	if !LimitsToOne(Tokenize("SELECT 1 FROM t LIMIT 1", 1)) {
		t.Fatal("limit 1 not found")
	}
	if LimitsToOne(Tokenize("SELECT 1 FROM t LIMIT 10", 1)) ||
		LimitsToOne(Tokenize("SELECT (SELECT 1 LIMIT 1)", 1)) {
		t.Fatal("limit 1 found where there is none")
	}
}
