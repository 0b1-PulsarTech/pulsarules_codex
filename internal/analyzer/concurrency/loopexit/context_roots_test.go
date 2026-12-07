package loopexit

import (
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"testing"
)

func TestCheckFileContextRoots(t *testing.T) {
	t.Parallel()

	testCases := append(goPositionCases(), goFreshRootCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "foo.go", testCase.source, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			hits := NewAnalyzer().roots.Go(fset, "foo.go", file)
			got := make([]string, 0, len(hits))
			for _, hit := range hits {
				got = append(got, hit.AnalyzerID+":"+strconv.Itoa(hit.Line))
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

type rootCase struct {
	name   string
	source string
	want   []string
}

func goPositionCases() []rootCase {
	return []rootCase{
		{
			name: "ctx after another parameter is flagged",
			source: "package foo\nimport \"context\"\n" +
				"func load(id string, ctx context.Context) {}\n",
			want: []string{"context-discipline/position:3"},
		},
		{
			name: "ctx first is clean",
			source: "package foo\nimport \"context\"\n" +
				"func load(ctx context.Context, id string) {}\n",
		},
		{
			name: "testing T before ctx in a helper is allowed",
			source: "package foo\nimport (\"context\"; \"testing\")\n" +
				"func helper(t *testing.T, ctx context.Context) {}\n",
		},
		{
			name: "grouped names count by position",
			source: "package foo\nimport \"context\"\n" +
				"func load(left, right int, ctx context.Context) {}\n",
			want: []string{"context-discipline/position:3"},
		},
		{
			name: "interface method and named func type are judged",
			source: "package foo\nimport \"context\"\n" +
				"type Loader interface { Load(n int, ctx context.Context) }\n" +
				"type Handler func(n int, ctx context.Context)\n",
			want: []string{"context-discipline/position:3", "context-discipline/position:4"},
		},
		{
			name: "func literal shape is dictated by its callback type",
			source: "package foo\nimport \"context\"\n" +
				"var run = func(n int, ctx context.Context) {}\n" +
				"func use() { apply(func(fix int, ctx context.Context) {}) }\n" +
				"func apply(func(int, context.Context)) {}\n",
		},
		{
			name: "blank ctx parameter is dictated by the signature",
			source: "package foo\nimport \"context\"\n" +
				"func serve(id string, _ context.Context) {}\n",
		},
		{
			name: "testing B and TB before ctx are allowed",
			source: "package foo\nimport (\"context\"; \"testing\")\n" +
				"func bench(b *testing.B, ctx context.Context) {}\n" +
				"func both(tb testing.TB, ctx context.Context) {}\n" +
				"func fuzz(f *testing.F, ctx context.Context) {}\n",
		},
		{
			name: "method receiver is not a parameter",
			source: "package foo\nimport \"context\"\n" +
				"type Repo struct{}\n" +
				"func (repo Repo) Load(ctx context.Context) {}\n",
		},
	}
}

func goFreshRootCases() []rootCase {
	return []rootCase{
		{
			name: "background inside a func with ctx is flagged",
			source: "package foo\nimport \"context\"\n" +
				"func load(ctx context.Context) {\n" +
				"\tuse(context.Background())\n" +
				"\tuse(context.TODO())\n}\n" +
				"func use(context.Context) {}\n",
			want: []string{"context-discipline/fresh-root:4", "context-discipline/fresh-root:5"},
		},
		{
			name: "background in a func without ctx is a legitimate root",
			source: "package foo\nimport \"context\"\n" +
				"func main() {\n\tuse(context.Background())\n}\n" +
				"func use(context.Context) {}\n",
		},
		{
			name: "func literal inside a ctx func inherits the param",
			source: "package foo\nimport \"context\"\n" +
				"func load(ctx context.Context) {\n" +
				"\tgo func() {\n\t\tuse(context.Background())\n\t}()\n}\n" +
				"func use(context.Context) {}\n",
			want: []string{"context-discipline/fresh-root:5"},
		},
		{
			name: "func literal with its own ctx param is judged",
			source: "package foo\nimport \"context\"\n" +
				"func load() {\n" +
				"\trun := func(ctx context.Context) {\n\t\tuse(context.Background())\n\t}\n\trun(nil)\n}\n" +
				"func use(context.Context) {}\n",
			want: []string{"context-discipline/fresh-root:5"},
		},
		{
			name: "WithoutCancel is the sanctioned detach",
			source: "package foo\nimport \"context\"\n" +
				"func load(ctx context.Context) {\n" +
				"\tuse(context.WithoutCancel(ctx))\n}\n" +
				"func use(context.Context) {}\n",
		},
		{
			name: "detach tag on the line above excuses it",
			source: "package foo\nimport \"context\"\n" +
				"func load(ctx context.Context) {\n" +
				"\t// detach: owned by the worker pool\n" +
				"\tuse(context.Background())\n" +
				"\tuse(context.TODO()) // detach: shutdown path\n}\n" +
				"func use(context.Context) {}\n",
		},
	}
}
