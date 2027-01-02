package earlyuses

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

const (
	absent = failures.ReturnAbsent
	value  = failures.ReturnValue
	failed = failures.ReturnError
)

func parse(tb testing.TB, body string) (*token.FileSet, *ast.File) {
	tb.Helper()
	text := "package x\n\nimport (\n\t\"errors\"\n\t\"fmt\"\n)\n\n" + body
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", text, 0)
	if err != nil {
		tb.Fatalf("parse: %v", err)
	}
	return fset, file
}

func outcome(line int, values ...failures.ReturnKind) failures.Outcome {
	return failures.Outcome{Line: line, Values: values}
}

type outcomesCase struct {
	name string
	body string
	want []failures.Outcome
}

func emptyCases() []outcomesCase {
	return []outcomesCase{
		{
			name: "nil, zero, blank text, false and an empty literal are absent",
			body: "func f() (*User, int, string, bool, User, float64, error) {\n" +
				"\treturn nil, 0, \"\", false, User{}, 0.0, nil\n}\n",
			want: []failures.Outcome{
				outcome(9, absent, absent, absent, absent, absent, absent, absent),
			},
		},
		{
			name: "a variable declared and never touched is absent",
			body: "func f() (User, error) {\n\tvar zero User\n\treturn zero, ErrGone\n}\n",
			want: []failures.Outcome{outcome(10, absent, failed)},
		},
		{
			name: "a declared variable that was filled is a value",
			body: "func f() (User, error) {\n\tvar user User\n\tuser.Name = \"a\"\n" +
				"\treturn user, nil\n}\n",
			want: []failures.Outcome{outcome(11, value, absent)},
		},
		{
			name: "a pointer to an empty literal and a sentinel number are values",
			body: "func f() (*User, int, error) {\n\treturn &User{}, -1, nil\n}\n",
			want: []failures.Outcome{outcome(9, value, value, absent)},
		},
	}
}

func errorCases() []outcomesCase {
	const carried, called = failures.ReturnCarried, failures.ReturnCall
	return []outcomesCase{
		{
			name: "an error variable inside its own nil check is an error",
			body: "func f() (*User, error) {\n\tuser, err := load()\n\tif ok && err != nil {\n" +
				"\t\treturn user, err\n\t}\n\treturn user, err\n}\n",
			want: []failures.Outcome{outcome(11, value, failed), outcome(13, value, carried)},
		},
		{
			name: "a built error, a sentinel of a package and an error value are errors",
			body: "func f(id string) (int, error) {\n\tswitch id {\n\tcase \"a\":\n" +
				"\t\treturn 0, errors.New(\"gone\")\n\tcase \"b\":\n" +
				"\t\treturn 0, fmt.Errorf(\"gone %s\", id)\n\tcase \"c\":\n" +
				"\t\treturn 0, fs.ErrNotExist\n\t}\n\treturn 0, &NotFound{id}\n}\n",
			want: []failures.Outcome{
				outcome(11, absent, failed), outcome(13, absent, failed),
				outcome(15, absent, failed), outcome(17, absent, failed),
			},
		},
		{
			name: "a passed-through call and a wrapped one are calls",
			body: "func f(id string) (*User, error) {\n\tif id == \"\" {\n" +
				"\t\treturn nil, wrap(id)\n\t}\n\treturn load(id)\n}\n",
			want: []failures.Outcome{outcome(10, absent, called), outcome(12, called, called)},
		},
		{
			name: "a return inside a closure is not the function's",
			body: "func f() (int, error) {\n\tretry(func() (int, error) { return 1, nil })\n" +
				"\treturn 0, nil\n}\n",
			want: []failures.Outcome{outcome(10, absent, absent)},
		},
		{
			name: "a naked return reads the named results",
			body: "func f() (total int, name string, err error) {\n\ttotal++\n" +
				"\tif err = run(); err != nil {\n\t\treturn\n\t}\n\treturn\n}\n",
			want: []failures.Outcome{
				outcome(11, value, absent, failed), outcome(13, value, absent, carried),
			},
		},
		{
			name: "one result has no outcomes",
			body: "func f() error {\n\treturn nil\n}\n",
		},
	}
}

func TestOutcomes(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(emptyCases(), errorCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset, file := parse(t, testCase.body)
			funcs := make([]syntax.Function, 1)
			Outcomes(fset, file, funcs)
			got, want := fmt.Sprintf("%+v", funcs[0].Outcomes), fmt.Sprintf("%+v", testCase.want)
			if got != want {
				t.Errorf("Outcomes = %s, want %s", got, want)
			}
		})
	}
}
