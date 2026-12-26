package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_TupleResults(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		def  string
		want []string
	}{
		{"builtin tuple", "def f() -> tuple[A, B, C, D]:", []string{"A", "B", "C", "D"}},
		{"typing Tuple", "def f() -> Tuple[A, B]:", []string{"A", "B"}},
		{"qualified Tuple", "def f() -> typing.Tuple[A, B, C]:", []string{"A", "B", "C"}},
		{"nested generic element", "def f() -> tuple[list[A], B]:", []string{"list[A]", "B"}},
		{"variadic tuple is a sequence", "def f() -> tuple[A, ...]:", nil},
		{"list is not a tuple", "def f() -> list[A]:", nil},
		{"quoted tuple", `def f() -> "tuple[A, B, C, D]":`, []string{"A", "B", "C", "D"}},
		{"single quoted Tuple", "def f() -> 'Tuple[A, list[B]]':", []string{"A", "list[B]"}},
		{"quoted variadic tuple", `def f() -> "tuple[A, ...]":`, nil},
		{"quoted list", `def f() -> "list[A, B]":`, nil},
		{"quoted plain name", `def f() -> "A":`, nil},
		{"quoted with an escape", `def f() -> "tuple[A, \x42]":`, nil},
		{"quoted statement list", `def f() -> "tuple[A, B]; x":`, nil},
		{"quoted broken expression", `def f() -> "tuple[A, B":`, nil},
		{"triple quoted", `def f() -> """tuple[A, B]""":`, nil},
		{"prefixed string", `def f() -> f"tuple[A, B]":`, nil},
		{"plain annotation", "def f() -> str:", nil},
		{"no annotation", "def f():", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collect(t, testCase.def, "    return x")
			if len(file.Functions) != 1 {
				t.Fatalf("functions = %d, want 1", len(file.Functions))
			}
			var got []string
			for _, result := range file.Functions[0].Results {
				got = append(got, result.Type)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("results = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollect_TestFunctions(t *testing.T) {
	t.Parallel()

	lines := []string{
		"def test_login():", "    pass",
		"def helper():", "    pass",
		"@pytest.fixture", "def client():", "    pass",
		"@pytest.fixture(scope='module')", "def db():", "    pass",
		"class TestAuth:", "    def test_ok(self):", "        pass",
		"    def setup(self):", "        pass",
		"f = lambda: 1",
	}
	want := map[string]bool{
		"test_login": true, "helper": false, "client": true, "db": true,
		"test_ok": true, "setup": false, "lambda": false,
	}
	got := map[string]bool{}
	for _, fn := range collect(t, lines...).Functions {
		got[fn.Name] = fn.Test
	}
	if len(got) != len(want) {
		t.Fatalf("functions = %v, want %v", got, want)
	}
	for name, isTest := range want {
		if got[name] != isTest {
			t.Errorf("%s Test = %v, want %v", name, got[name], isTest)
		}
	}
}

func TestCollect_FunctionResultsAlignWithMethods(t *testing.T) {
	t.Parallel()

	file := collect(
		t,
		"class K:", "    def m(self) -> tuple[A, B]:", "        return x",
		"def m() -> tuple[A, B, C]:", "    return x",
	)
	counts := map[syntax.FunctionKind]int{}
	for _, fn := range file.Functions {
		counts[fn.Kind] = len(fn.Results)
	}
	if counts[syntax.FuncMethod] != 2 || counts[syntax.FuncFunction] != 3 {
		t.Errorf("result counts by kind = %v, want method 2 and function 3", counts)
	}
}
