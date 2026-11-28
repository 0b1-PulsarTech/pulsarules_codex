package migrationdml

import (
	"reflect"
	"slices"
	"testing"
)

type scanCase struct {
	name       string
	src        string
	statements []statement
	markers    []marker
}

func TestScan(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(statementCases(), skippedCases(), markerCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := scan(testCase.src)
			if !reflect.DeepEqual(got.statements, testCase.statements) {
				t.Errorf("statements = %+v, want %+v", got.statements, testCase.statements)
			}
			if !reflect.DeepEqual(got.markers, testCase.markers) {
				t.Errorf("markers = %+v, want %+v", got.markers, testCase.markers)
			}
		})
	}
}

func statementCases() []scanCase {
	return []scanCase{
		{name: "empty"},
		{
			name:       "insert at file start",
			src:        "INSERT INTO t VALUES (1);",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{
			name:       "lowercase keyword",
			src:        "update t set a = 1;",
			statements: []statement{{keyword: "UPDATE", line: 1}},
		},
		{
			name:       "second statement on a later line",
			src:        "CREATE TABLE t (a int);\n\nDELETE FROM t;",
			statements: []statement{{keyword: "DELETE", line: 3}},
		},
		{
			name:       "merge",
			src:        "MERGE INTO t USING s ON true;",
			statements: []statement{{keyword: "MERGE", line: 1}},
		},
		{
			name:       "line counts survive a block comment and a string",
			src:        "/* a\nb */\nSELECT 'x\ny';\nINSERT INTO t VALUES (1);",
			statements: []statement{{keyword: "INSERT", line: 5}},
		},
	}
}

func skippedCases() []scanCase {
	return []scanCase{
		{name: "keyword in line comment", src: "-- DELETE FROM t;\nSELECT 1;"},
		{name: "keyword in block comment", src: "/* UPDATE t\nset a = 1; */ SELECT 1;"},
		{name: "keyword in string", src: "SELECT 'a; DELETE FROM t';"},
		{name: "keyword in escaped string", src: "SELECT 'it''s; DELETE FROM t';"},
		{name: "keyword in quoted identifier", src: "SELECT \"x; UPDATE\" FROM t;"},
		{name: "keyword in dollar quote", src: "DO $body$ begin; DELETE FROM t; end $body$;"},
		{name: "unterminated dollar quote", src: "DO $b$ DELETE FROM t;"},
		{
			name: "foreign key clause is not a statement",
			src:  "CREATE TABLE t (a int REFERENCES u ON DELETE CASCADE ON UPDATE CASCADE);",
		},
		{name: "select for update", src: "SELECT * FROM t FOR UPDATE;"},
		{name: "positional parameter", src: "SELECT $1;"},
	}
}

func markerCases() []scanCase {
	const insert = "INSERT INTO t VALUES (1);"
	return []scanCase{
		{
			name: "marker with reason covers the next statement",
			src: "SELECT 1;\n-- pulsarules:reference-seed countries\n" + insert +
				"\nDELETE FROM t;",
			statements: []statement{
				{keyword: "INSERT", line: 3, covered: true}, {keyword: "DELETE", line: 4},
			},
			markers: []marker{{line: 2, reason: "countries"}},
		},
		{
			name: "marker before any code covers the file",
			src: "-- pulsarules:reference-seed lookup rows\n" + insert +
				"\nUPDATE t SET a = 2;",
			statements: []statement{
				{keyword: "INSERT", line: 2, covered: true},
				{keyword: "UPDATE", line: 3, covered: true},
			},
			markers: []marker{{line: 1, reason: "lookup rows"}},
		},
		{
			name:       "marker without reason covers nothing",
			src:        "-- pulsarules:reference-seed\n" + insert,
			statements: []statement{{keyword: "INSERT", line: 2}},
			markers:    []marker{{line: 1}},
		},
		{
			name:       "marker with blank reason covers nothing",
			src:        "SELECT 1;\n-- pulsarules:reference-seed   \n" + insert,
			statements: []statement{{keyword: "INSERT", line: 3}},
			markers:    []marker{{line: 2}},
		},
		{name: "marker word boundary", src: "-- pulsarules:reference-seedling x\nSELECT 1;"},
		{
			name: "marker after a statement end does not reach back",
			src: "SELECT 1;\n" + insert +
				"\n-- pulsarules:reference-seed late\nSELECT 2;",
			statements: []statement{{keyword: "INSERT", line: 2}},
			markers:    []marker{{line: 3, reason: "late"}},
		},
	}
}
