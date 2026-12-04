package facts

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func fingerprintOf(t *testing.T, name, text string) syntax.Function {
	t.Helper()

	for _, fn := range collectOf(t, text, Options{}).Functions {
		if fn.Name == name {
			return fn
		}
	}
	t.Fatalf("no function %q in %q", name, text)
	return syntax.Function{}
}

func TestFingerprint_Equality(t *testing.T) {
	t.Parallel()

	const base = "function f(x: number) {\n  const y = x + 1;\n  return y;\n}\n"
	testCases := []struct {
		name string
		fn   string
		text string
		same bool
	}{
		{"identical", "f", base, true},
		{
			"comments and blank lines differ", "f",
			"// top\n\nfunction f(x: number) {\n  const y = x + 1; /* c */\n\n  return y;\n}\n",
			true,
		},
		{
			"function name is not in the shape", "g",
			"function g(x: number) {\n  const y = x + 1;\n  return y;\n}\n", true,
		},
		{
			"literal differs", "f",
			"function f(x: number) {\n  const y = x + 2;\n  return y;\n}\n", false,
		},
		{
			"operator differs", "f",
			"function f(x: number) {\n  const y = x - 1;\n  return y;\n}\n", false,
		},
		{
			"local name differs", "f",
			"function f(x: number) {\n  const z = x + 1;\n  return z;\n}\n", false,
		},
	}
	want := fingerprintOf(t, "f", base).Fingerprint
	if want == "" {
		t.Fatal("base fingerprint is empty")
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := fingerprintOf(t, testCase.fn, testCase.text).Fingerprint
			if (got == want) != testCase.same {
				t.Fatalf("fingerprint equal = %v, want %v", got == want, testCase.same)
			}
		})
	}
}

func TestFingerprint_Statements(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want int
	}{
		{"flat", "function f() {\n  const a = 1;\n  const b = 2;\n  return a + b;\n}\n", 3},
		{
			"nested blocks count their statements",
			"function f(x: number) {\n  if (x) {\n    x++;\n  } else {\n    x--;\n  }\n  return x;\n}\n",
			4,
		},
		{
			"a closure body is skipped",
			"function f() {\n  const g = () => {\n    a();\n    b();\n  };\n  return g;\n}\n",
			2,
		},
		{"an expression arrow body has none", "const f = (x: number) => x + 1;\n", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := fingerprintOf(t, "f", testCase.text).Statements; got != testCase.want {
				t.Fatalf("Statements = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestFingerprint_Methods(t *testing.T) {
	t.Parallel()

	const text = "class C {\n  run() {\n    const a = 1;\n    return a;\n  }\n}\n"
	if fingerprintOf(t, "run", text).Fingerprint == "" {
		t.Fatal("a class method has no fingerprint")
	}
}

func TestFingerprint_OverloadDefaultDoesNotShiftOthers(t *testing.T) {
	t.Parallel()

	const text = "function f(cb = () => 1): void;\nfunction f(cb = () => 1) {\n  return cb();\n}\n" +
		"function g(x: number): [number, string] {\n  return [x, \"\"];\n}\n"
	got := fingerprintOf(t, "g", text)
	if got.Fingerprint == "" || got.Statements != 1 {
		t.Fatalf("g = fingerprint %q, statements %d", got.Fingerprint, got.Statements)
	}
	if len(got.Results) != 2 {
		t.Fatalf("g results = %v", got.Results)
	}
}
