package sqlsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type statementCase struct {
	name string
	src  string
	want []syntax.Statement
}

func TestStatements(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(ddlCases(), dmlCases(), dialectCases(), sqlcCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := statements(testCase.src)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("statements =\n%+v\nwant\n%+v", got, testCase.want)
			}
		})
	}
}

func ddlCases() []statementCase {
	return []statementCase{
		{name: "empty file"},
		{name: "comment only", src: "-- nothing here\n/* nor here */\n"},
		{
			name: "two create tables on their lines",
			src:  "CREATE TABLE a (id int);\n\ncreate table b (id int);\n",
			want: []syntax.Statement{
				{Kind: syntax.StmtCreateTable, Table: "a", Line: 1},
				{Kind: syntax.StmtCreateTable, Table: "b", Line: 3},
			},
		},
		{
			name: "if not exists and a schema-qualified quoted name",
			src:  `CREATE TABLE IF NOT EXISTS "public"."lead" (id int);`,
			want: []syntax.Statement{{Kind: syntax.StmtCreateTable, Table: "public.lead", Line: 1}},
		},
		{
			name: "modifiers before the object",
			src: "CREATE UNLOGGED TABLE a (id int);\nCREATE UNIQUE INDEX a_idx ON a (id);\n" +
				"CREATE OR REPLACE VIEW v AS SELECT id FROM a;",
			want: []syntax.Statement{
				{Kind: syntax.StmtCreateTable, Table: "a", Line: 1},
				{Kind: "CREATE INDEX", Table: "a", Line: 2},
				{Kind: "CREATE VIEW", Line: 3},
			},
		},
		{
			name: "alter and drop name their table",
			src:  "ALTER TABLE ONLY a ADD COLUMN b int;\nDROP TABLE IF EXISTS c;",
			want: []syntax.Statement{
				{Kind: "ALTER TABLE", Table: "a", Line: 1},
				{Kind: "DROP TABLE", Table: "c", Line: 2},
			},
		},
		{
			name: "function body is one statement",
			src: "CREATE FUNCTION f() RETURNS trigger AS $$\nBEGIN\n  INSERT INTO x VALUES (1);\n" +
				"  RETURN NEW;\nEND;\n$$ LANGUAGE plpgsql;\nCREATE TRIGGER t BEFORE INSERT ON a " +
				"FOR EACH ROW EXECUTE FUNCTION f();",
			want: []syntax.Statement{
				{Kind: "CREATE FUNCTION", Line: 1},
				{Kind: "CREATE TRIGGER", Table: "a", Line: 7},
			},
		},
	}
}

func dmlCases() []statementCase {
	return []statementCase{
		{
			name: "dml targets",
			src: "INSERT INTO a (id) VALUES (1);\nUPDATE ONLY b SET x = 1;\nDELETE FROM c WHERE id = 1;\n" +
				"TRUNCATE TABLE d;\nSELECT 1;",
			want: []syntax.Statement{
				{Kind: "INSERT", Table: "a", Line: 1},
				{Kind: "UPDATE", Table: "b", Line: 2},
				{Kind: "DELETE", Table: "c", Line: 3},
				{Kind: "TRUNCATE", Table: "d", Line: 4},
				{Kind: "SELECT", Line: 5},
			},
		},
		{
			name: "select reads its top-level from, not a subquery",
			src:  "SELECT (SELECT max(id) FROM inner_t) AS top FROM outer_t;",
			want: []syntax.Statement{{Kind: "SELECT", Table: "outer_t", Line: 1}},
		},
		{
			name: "with list resolves to the main statement",
			src: "WITH moved AS (DELETE FROM a RETURNING *)\n" +
				"INSERT INTO b SELECT * FROM moved;",
			want: []syntax.Statement{{Kind: "INSERT", Table: "b", Line: 1}},
		},
		{
			name: "keywords in strings and comments do not split",
			src:  "SELECT 'a; DROP TABLE x' FROM t; -- CREATE TABLE y;\n",
			want: []syntax.Statement{{Kind: "SELECT", Table: "t", Line: 1}},
		},
		{
			name: "statement starting with punctuation has no kind",
			src:  "(SELECT 1);",
			want: []syntax.Statement{{Line: 1}},
		},
	}
}

func dialectCases() []statementCase {
	return []statementCase{
		{
			name: "mysql backticks",
			src:  "CREATE TABLE `shop`.`order` (id int);\nINSERT INTO `order` VALUES (1);",
			want: []syntax.Statement{
				{Kind: syntax.StmtCreateTable, Table: "shop.order", Line: 1},
				{Kind: "INSERT", Table: "order", Line: 2},
			},
		},
		{
			name: "quoted identifiers keep case and unquoted fold to lower",
			src:  "CREATE TABLE \"Public\".\"Order\" (id int);\nCREATE TABLE Lead (id int);",
			want: []syntax.Statement{
				{Kind: syntax.StmtCreateTable, Table: "Public.Order", Line: 1},
				{Kind: syntax.StmtCreateTable, Table: "lead", Line: 2},
			},
		},
		{
			name: "postgres do block",
			src:  "DO $$ BEGIN CREATE TABLE z (id int); END $$;\nCREATE TABLE a (id int);",
			want: []syntax.Statement{
				{Kind: "DO", Line: 1},
				{Kind: syntax.StmtCreateTable, Table: "a", Line: 2},
			},
		},
	}
}

func sqlcCases() []statementCase {
	return []statementCase{
		{
			name: "sqlc names attach to their statements",
			src: "-- name: GetLead :one\nSELECT * FROM lead\nWHERE id = $1;\n\n" +
				"-- name: InsertLead :exec\nINSERT INTO lead (id) VALUES ($1);\n",
			want: []syntax.Statement{
				{Kind: "SELECT", Table: "lead", Query: "GetLead", Line: 2},
				{Kind: "INSERT", Table: "lead", Query: "InsertLead", Line: 6},
			},
		},
		{
			name: "a header splits a query with no semicolon",
			src: "-- name: ListA :many\nSELECT * FROM a\n" +
				"-- name: ListB :many\nSELECT * FROM b",
			want: []syntax.Statement{
				{Kind: "SELECT", Table: "a", Query: "ListA", Line: 2},
				{Kind: "SELECT", Table: "b", Query: "ListB", Line: 4},
			},
		},
	}
}
