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

	testCases := slices.Concat(
		statementCases(),
		skippedCases(),
		markerCases(),
		doBlockCases(),
		cteCases(),
		escapeCases(),
		truncateCopyCases(),
		eofCases(),
	)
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
		{
			name: "function body is skipped",
			src:  "CREATE FUNCTION f() RETURNS void AS $$ BEGIN DELETE FROM t; END $$ LANGUAGE plpgsql;",
		},
		{
			name: "trigger function body is skipped",
			src:  "CREATE TRIGGER x AFTER INSERT ON t EXECUTE FUNCTION g(); SELECT $b$ DELETE FROM t; $b$;",
		},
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

func doBlockCases() []scanCase {
	return []scanCase{
		{
			name:       "do block insert",
			src:        "DO $$ BEGIN INSERT INTO t VALUES (1); END $$;",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{
			name:       "do block with a tag and a later line",
			src:        "DO $seed$\nBEGIN\n  INSERT INTO t VALUES (1);\nEND\n$seed$;",
			statements: []statement{{keyword: "INSERT", line: 3}},
		},
		{
			name:       "do block statement after then",
			src:        "DO $$ BEGIN IF true THEN DELETE FROM t; END IF; END $$;",
			statements: []statement{{keyword: "DELETE", line: 1}},
		},
		{
			name:       "do block inherits the file marker",
			src:        "-- pulsarules:reference-seed r\nDO $$ BEGIN INSERT INTO t VALUES (1); END $$;",
			statements: []statement{{keyword: "INSERT", line: 2, covered: true}},
			markers:    []marker{{line: 1, reason: "r"}},
		},
		{
			name:       "statement after the do block is still scanned",
			src:        "DO $$ BEGIN NULL; END $$;\nDELETE FROM t;",
			statements: []statement{{keyword: "DELETE", line: 2}},
		},
		{
			name: "do block keyword in a string",
			src:  "DO $$ BEGIN RAISE NOTICE 'DELETE FROM t'; END $$;",
		},
		{name: "unterminated do block", src: "DO $b$ BEGIN DELETE FROM t;"},
	}
}

func cteCases() []scanCase {
	return []scanCase{
		{
			name:       "cte insert",
			src:        "WITH x AS (SELECT 1) INSERT INTO t SELECT * FROM x;",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{
			name:       "cte with two lists and a column list",
			src:        "WITH RECURSIVE a(n) AS (SELECT 1), b AS (SELECT 2) UPDATE t SET a = 1;",
			statements: []statement{{keyword: "UPDATE", line: 1}},
		},
		{
			name:       "cte delete and merge",
			src:        "WITH x AS (SELECT 1) DELETE FROM t; WITH y AS (SELECT 1) MERGE INTO t USING y ON true;",
			statements: []statement{{keyword: "DELETE", line: 1}, {keyword: "MERGE", line: 1}},
		},
		{
			name:       "data modifying cte under a select",
			src:        "WITH d AS (DELETE FROM t RETURNING *) SELECT * FROM d;",
			statements: []statement{{keyword: "DELETE", line: 1}},
		},
		{
			name:       "data modifying cte under an insert is one finding",
			src:        "WITH d AS (DELETE FROM t RETURNING *) INSERT INTO u SELECT * FROM d;",
			statements: []statement{{keyword: "DELETE", line: 1}},
		},
		{name: "plain cte select", src: "WITH x AS (SELECT 1) SELECT * FROM x;"},
		{name: "cte select for update", src: "WITH x AS (SELECT 1) SELECT * FROM t FOR UPDATE;"},
		{
			name:       "explain analyze delete",
			src:        "EXPLAIN ANALYZE DELETE FROM t;",
			statements: []statement{{keyword: "DELETE", line: 1}},
		},
		{
			name:       "explain analyze verbose update",
			src:        "EXPLAIN ANALYZE VERBOSE UPDATE t SET a = 1;",
			statements: []statement{{keyword: "UPDATE", line: 1}},
		},
		{
			name:       "explain with options",
			src:        "EXPLAIN (ANALYZE, VERBOSE) INSERT INTO t VALUES (1);",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{
			name:       "explain a cte insert",
			src:        "EXPLAIN WITH x AS (SELECT 1) INSERT INTO t SELECT 1;",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{name: "explain select", src: "EXPLAIN ANALYZE SELECT * FROM t;"},
		{
			name:       "marker covers a cte insert",
			src:        "SELECT 1;\n-- pulsarules:reference-seed r\nWITH x AS (SELECT 1) INSERT INTO t SELECT 1;",
			statements: []statement{{keyword: "INSERT", line: 3, covered: true}},
			markers:    []marker{{line: 2, reason: "r"}},
		},
	}
}

func escapeCases() []scanCase {
	return []scanCase{
		{
			name:       "backslash quote inside an E string",
			src:        "SELECT E'it\\'s'; INSERT INTO t VALUES (1);",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{
			name:       "lowercase e string with an escaped backslash",
			src:        "SELECT e'a\\\\'; INSERT INTO t VALUES (1);",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{
			name:       "plain string keeps a trailing backslash",
			src:        "SELECT 'a\\'; INSERT INTO t VALUES (1);",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{
			name:       "e inside a word is not an escape prefix",
			src:        "SELECT name'a\\'; INSERT INTO t VALUES (1);",
			statements: []statement{{keyword: "INSERT", line: 1}},
		},
		{name: "keyword hidden behind an escaped quote", src: "SELECT E'a\\'; DELETE FROM t';"},
	}
}

func truncateCopyCases() []scanCase {
	return []scanCase{
		{
			name:       "truncate",
			src:        "TRUNCATE TABLE t;",
			statements: []statement{{keyword: "TRUNCATE", line: 1}},
		},
		{
			name:       "copy from stdin",
			src:        "COPY t (a, b) FROM STDIN;",
			statements: []statement{{keyword: "COPY", line: 1}},
		},
		{
			name:       "copy from a file",
			src:        "COPY t FROM '/data/t.csv';",
			statements: []statement{{keyword: "COPY", line: 1}},
		},
		{name: "copy to is a read", src: "COPY t TO STDOUT;"},
		{name: "copy of a query is a read", src: "COPY (SELECT 1 FROM t) TO STDOUT;"},
		{
			name:       "file marker covers truncate",
			src:        "-- pulsarules:reference-seed r\nTRUNCATE t;",
			statements: []statement{{keyword: "TRUNCATE", line: 2, covered: true}},
			markers:    []marker{{line: 1, reason: "r"}},
		},
	}
}

func eofCases() []scanCase {
	return []scanCase{
		{name: "unterminated E string", src: "SELECT E'abc"},
		{name: "E string ending in a backslash", src: "SELECT E'abc\\"},
		{name: "unterminated plain string", src: "SELECT 'abc"},
		{name: "unterminated quoted identifier", src: "SELECT \"abc"},
		{name: "unterminated dollar tag", src: "SELECT $tag$ INSERT INTO t"},
		{name: "unterminated DO body", src: "DO $$ INSERT INTO t VALUES (1);"},
		{name: "unterminated block comment", src: "/* INSERT INTO t"},
		{name: "block comment opener only", src: "/*"},
		{name: "line comment opener only", src: "--"},
		{name: "file ending right after DO", src: "DO"},
		{name: "file ending right after DO and space", src: "DO "},
	}
}
