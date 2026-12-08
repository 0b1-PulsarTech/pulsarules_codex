package lifetimes

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestContainsMatch_StopsAtNestedLoopAndFuncLit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   bool
	}{
		{
			name: "a direct receive in this loop's body is found",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tfor {\n" +
				"\t\t<-ticker.C\n" +
				"\t}\n" +
				"}\n",
			want: true,
		},
		{
			name: "a receive inside a nested loop is not this loop's",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tfor {\n" +
				"\t\tfor {\n" +
				"\t\t\t<-ticker.C\n" +
				"\t\t}\n" +
				"\t}\n" +
				"}\n",
			want: false,
		},
		{
			name: "a receive inside a nested closure is not this loop's",
			source: "package foo\n" +
				"import \"time\"\n" +
				"func run(ticker *time.Ticker) {\n" +
				"\tfor {\n" +
				"\t\tgo func() {\n" +
				"\t\t\t<-ticker.C\n" +
				"\t\t}()\n" +
				"\t}\n" +
				"}\n",
			want: false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body := parseFirstForBody(t, testCase.source)
			scope := channelScope{typedIdents: map[string]bool{"ticker": true}}
			got := containsDotCReceive(body, scope)
			if got != testCase.want {
				t.Fatalf("containsDotCReceive() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func parseFirstForBody(t *testing.T, source string) *ast.BlockStmt {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "foo.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}

	var body *ast.BlockStmt
	ast.Inspect(file, func(node ast.Node) bool {
		if body != nil {
			return false
		}
		if forStmt, ok := node.(*ast.ForStmt); ok {
			body = forStmt.Body
			return false
		}
		return true
	})
	if body == nil {
		t.Fatal("no for statement found in source")
	}
	return body
}
