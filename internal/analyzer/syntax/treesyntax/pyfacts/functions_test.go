package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type shape struct {
	Name                     string
	Kind                     syntax.FunctionKind
	Line, BodyStart, BodyEnd int
	Params, NamedOnly        int
	Nested                   bool
}

func shapesOf(file syntax.File) []shape {
	shapes := make([]shape, 0, len(file.Functions))
	for _, fn := range file.Functions {
		shapes = append(shapes, shape{
			Name: fn.Name, Kind: fn.Kind, Line: fn.Line, BodyStart: fn.BodyStart,
			BodyEnd: fn.BodyEnd, Params: fn.Params, NamedOnly: fn.NamedOnly, Nested: fn.Nested,
		})
	}
	return shapes
}

type shapeCase struct {
	name  string
	lines []string
	want  []shape
}

func assertShapes(t *testing.T, testCases []shapeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := shapesOf(collect(t, testCase.lines...))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("functions\n got %+v\nwant %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_Functions(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{
			name:  "parameter kinds",
			lines: []string{"def f(a, b=1, *args, c, d: int = 3, **kw):", "    pass"},
			want: []shape{{
				Name: "f", Kind: syntax.FuncFunction, Line: 1, BodyStart: 1, BodyEnd: 2,
				Params: 6, NamedOnly: 3,
			}},
		},
		{
			name:  "bare star and slash",
			lines: []string{"def f(a, /, b, *, c):", "    pass"},
			want: []shape{{
				Name: "f", Kind: syntax.FuncFunction, Line: 1, BodyStart: 1, BodyEnd: 2,
				Params: 3, NamedOnly: 1,
			}},
		},
		{
			name:  "method skips self",
			lines: []string{"class K:", "    def m(self, x):", "        return x"},
			want: []shape{{
				Name: "m", Kind: syntax.FuncMethod, Line: 2, BodyStart: 2, BodyEnd: 3, Params: 1,
			}},
		},
		{
			name: "constructor and accessor",
			lines: []string{
				"class K:", "    def __init__(self, a):", "        pass",
				"    @property", "    def size(self):", "        return 1",
			},
			want: []shape{
				{
					Name:      "__init__",
					Kind:      syntax.FuncConstructor,
					Line:      2,
					BodyStart: 2,
					BodyEnd:   3,
					Params:    1,
				},
				{Name: "size", Kind: syntax.FuncAccessor, Line: 5, BodyStart: 5, BodyEnd: 6},
			},
		},
		{
			name:  "decorated async keeps the def line",
			lines: []string{"@deco", "async def go(x):", "    await x"},
			want: []shape{{
				Name: "go", Kind: syntax.FuncFunction, Line: 2, BodyStart: 2, BodyEnd: 3, Params: 1,
			}},
		},
		{
			name:  "one line body",
			lines: []string{"def f(a): return a"},
			want: []shape{{
				Name: "f", Kind: syntax.FuncFunction, Line: 1, BodyStart: 1, BodyEnd: 1, Params: 1,
			}},
		},
	}
	assertShapes(t, testCases)
}

func TestCollect_FunctionUnits(t *testing.T) {
	t.Parallel()

	testCases := []shapeCase{
		{
			name: "lambda bound and loose",
			lines: []string{
				"def outer():", "    keep = lambda q: q", "    return sorted(x, key=lambda v: v)",
			},
			want: []shape{
				{Name: "outer", Kind: syntax.FuncFunction, Line: 1, BodyStart: 1, BodyEnd: 3},
				{
					Name:      "keep",
					Kind:      syntax.FuncClosure,
					Line:      2,
					BodyStart: 2,
					BodyEnd:   2,
					Params:    1,
				},
				{
					Name: "lambda", Kind: syntax.FuncClosure, Line: 3, BodyStart: 3, BodyEnd: 3,
					Params: 1, Nested: true,
				},
			},
		},
		{
			name:  "nested def is its own unit",
			lines: []string{"def outer():", "    def inner(a, b):", "        pass"},
			want: []shape{
				{Name: "outer", Kind: syntax.FuncFunction, Line: 1, BodyStart: 1, BodyEnd: 3},
				{
					Name:      "inner",
					Kind:      syntax.FuncFunction,
					Line:      2,
					BodyStart: 2,
					BodyEnd:   3,
					Params:    2,
				},
			},
		},
	}
	assertShapes(t, testCases)
}

func TestCollect_NamedOnlyParams(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		head string
		want [2]int
	}{
		{
			name: "plain parameters stay positional",
			head: "def f(a, b=1, c: int = 2):",
			want: [2]int{3, 0},
		},
		{
			name: "a bare star makes what follows named only",
			head: "def f(a, *, b, c=1):",
			want: [2]int{3, 2},
		},
		{name: "variadic positionals count once", head: "def f(a, *args):", want: [2]int{2, 0}},
		{
			name: "a typed variadic opens the named only run",
			head: "def f(*args: int, b: str):",
			want: [2]int{2, 1},
		},
		{name: "keyword variadics are named only", head: "def f(a, **kwargs):", want: [2]int{2, 1}},
		{
			name: "typed keyword variadics are named only",
			head: "def f(a, **kwargs: int):",
			want: [2]int{2, 1},
		},
		{
			name: "a positional only marker changes nothing",
			head: "def f(a, /, b):",
			want: [2]int{2, 0},
		},
		{
			name: "a free function counts a self parameter",
			head: "def f(self, *, a):",
			want: [2]int{2, 1},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fn := collect(t, testCase.head, "    pass").Functions[0]
			if got := [2]int{fn.Params, fn.NamedOnly}; got != testCase.want {
				t.Fatalf("params, named only = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollect_NamedOnlyParams_Receiver(t *testing.T) {
	t.Parallel()

	fn := collect(t, "class Box:", "    def run(self, *, a):", "        pass").Functions[0]
	if got, want := [2]int{fn.Params, fn.NamedOnly}, [2]int{1, 1}; got != want {
		t.Fatalf("params, named only = %v, want %v", got, want)
	}
}

func TestCollect_ParamFlags(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.Param
	}{
		{name: "none", lines: []string{"def f(a: int, b):", "    pass"}},
		{
			name:  "annotated bool with and without default",
			lines: []string{"def f(a: bool, b: int, c: bool = True):", "    pass"},
			want:  []syntax.Param{{Name: "a", Line: 1}, {Name: "c", Line: 1, Pos: 2}},
		},
		{
			name: "bool on a later line",
			lines: []string{
				"def f(", "    a,", "    flag: bool = False,", "):", "    pass",
			},
			want: []syntax.Param{{Name: "flag", Line: 3, Pos: 1}},
		},
		{
			name:  "unannotated default is not a flag",
			lines: []string{"def f(a=True):", "    pass"},
		},
		{
			name:  "keyword-only bool after a bare star is named",
			lines: []string{"def f(a: bool, *, b: bool = False):", "    pass"},
			want:  []syntax.Param{{Name: "a", Line: 1}, {Name: "b", Line: 1, Named: true, Pos: 1}},
		},
		{
			name:  "keyword-only bool after typed star args is named",
			lines: []string{"def f(*args: int, b: bool):", "    pass"},
			want:  []syntax.Param{{Name: "b", Line: 1, Named: true, Pos: 1}},
		},
		{
			name:  "keyword-only bool after star args is named",
			lines: []string{"def f(*args, b: bool):", "    pass"},
			want:  []syntax.Param{{Name: "b", Line: 1, Named: true, Pos: 1}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).Functions[0].Flags
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("flags %+v, want %+v", got, testCase.want)
			}
		})
	}
}
