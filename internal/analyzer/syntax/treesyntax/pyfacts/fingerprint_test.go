package pyfacts

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func fingerprintOf(t *testing.T, name string, lines ...string) syntax.Function {
	t.Helper()

	for _, fn := range collect(t, lines...).Functions {
		if fn.Name == name {
			return fn
		}
	}
	t.Fatalf("no function %q", name)
	return syntax.Function{}
}

func TestFingerprint_Equality(t *testing.T) {
	t.Parallel()

	base := []string{"def f(x):", "    y = x + 1", "    return y"}
	testCases := []struct {
		name  string
		fn    string
		lines []string
		same  bool
	}{
		{"identical", "f", base, true},
		{
			"comments and blank lines differ", "f",
			[]string{"# top", "", "def f(x):", "    y = x + 1  # note", "", "    return y"},
			true,
		},
		{
			"function name is not in the shape", "g",
			[]string{"def g(x):", "    y = x + 1", "    return y"},
			true,
		},
		{"literal differs", "f", []string{"def f(x):", "    y = x + 2", "    return y"}, false},
		{"operator differs", "f", []string{"def f(x):", "    y = x - 1", "    return y"}, false},
		{"local name differs", "f", []string{"def f(x):", "    z = x + 1", "    return z"}, false},
	}
	want := fingerprintOf(t, "f", base...).Fingerprint
	if want == "" {
		t.Fatal("base fingerprint is empty")
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := fingerprintOf(t, testCase.fn, testCase.lines...).Fingerprint
			if (got == want) != testCase.same {
				t.Fatalf("fingerprint equal = %v, want %v", got == want, testCase.same)
			}
		})
	}
}

func TestFingerprint_ReturnAnnotation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		left string
		same bool
	}{
		{"same annotation", "int", true},
		{"other annotation", "str", false},
		{"no annotation", "", false},
	}
	right := fingerprintOf(t, "f", "def f(x) -> int:", "    y = x + 1", "    return y")
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			head := "def f(x):"
			if testCase.left != "" {
				head = "def f(x) -> " + testCase.left + ":"
			}
			left := fingerprintOf(t, "f", head, "    y = x + 1", "    return y")
			if (left.Fingerprint == right.Fingerprint) != testCase.same {
				t.Fatalf("fingerprints equal = %v, want %v", !testCase.same, testCase.same)
			}
		})
	}
}

func TestFingerprint_Statements(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  int
	}{
		{"flat", []string{"def f():", "    a = 1", "    b = 2", "    return a + b"}, 3},
		{
			"nested blocks count their statements",
			[]string{
				"def f(x):",
				"    if x:",
				"        x += 1",
				"    else:",
				"        x -= 1",
				"    return x",
			},
			4,
		},
		{
			"a nested def is one statement",
			[]string{"def f():", "    def g():", "        a = 1", "        b = 2", "    return g"},
			2,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := fingerprintOf(t, "f", testCase.lines...).Statements; got != testCase.want {
				t.Fatalf("Statements = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestFingerprint_OnlyPlainFunctions(t *testing.T) {
	t.Parallel()

	file := collect(
		t,
		"class C:",
		"    def __init__(self):",
		"        self.a = 1",
		"    def run(self):",
		"        return 1",
		"g = lambda value: value + 1",
	)
	for _, fn := range file.Functions {
		wantSet := fn.Kind == syntax.FuncMethod
		if (fn.Fingerprint != "") != wantSet {
			t.Fatalf(
				"%s (%s) fingerprint set = %v, want %v",
				fn.Name,
				fn.Kind,
				fn.Fingerprint != "",
				wantSet,
			)
		}
	}
}
