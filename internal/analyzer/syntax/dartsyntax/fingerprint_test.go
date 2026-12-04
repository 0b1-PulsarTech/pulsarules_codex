package dartsyntax

import (
	"encoding/hex"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func fingerprintOf(t *testing.T, name, content string) syntax.Function {
	t.Helper()

	file := summarizeInline(t, map[string]string{"lib/a.dart": content})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	return functionNamed(t, file, name)
}

func TestHelperFingerprint_Equality(t *testing.T) {
	t.Parallel()

	const base = "int f(int x) {\n  final y = x + 1;\n  return y;\n}\n"
	testCases := []struct {
		name    string
		fn      string
		content string
		same    bool
	}{
		{"identical", "f", base, true},
		{
			"comments and blank lines differ", "f",
			"// top\n\nint f(int x) {\n  final y = x + 1; /* c */\n\n  return y;\n}\n", true,
		},
		{
			"function name is not in the shape",
			"g",
			"int g(int x) {\n  final y = x + 1;\n  return y;\n}\n",
			true,
		},
		{"literal differs", "f", "int f(int x) {\n  final y = x + 2;\n  return y;\n}\n", false},
		{"operator differs", "f", "int f(int x) {\n  final y = x - 1;\n  return y;\n}\n", false},
		{"local name differs", "f", "int f(int x) {\n  final z = x + 1;\n  return z;\n}\n", false},
		{"return type differs", "f", "num f(int x) {\n  final y = x + 1;\n  return y;\n}\n", false},
		{
			"type parameters differ", "f",
			"int f<T>(int x) {\n  final y = x + 1;\n  return y;\n}\n", false,
		},
	}
	want := fingerprintOf(t, "f", base).Fingerprint
	if want == "" {
		t.Fatal("base fingerprint is empty")
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := fingerprintOf(t, testCase.fn, testCase.content).Fingerprint
			if (got == want) != testCase.same {
				t.Fatalf("fingerprint equal = %v, want %v", got == want, testCase.same)
			}
		})
	}
}

func TestHelperFingerprint_Statements(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		want    int
	}{
		{"flat", "int f() {\n  final a = 1;\n  final b = 2;\n  return a + b;\n}\n", 3},
		{
			"nested blocks count their statements",
			"int f(int x) {\n  if (x > 0) {\n    x++;\n  } else {\n    x--;\n  }\n  return x;\n}\n",
			4,
		},
		{
			"a closure body is skipped",
			"Function f() {\n  final g = () {\n    a();\n    b();\n  };\n  return g;\n}\n",
			2,
		},
		{"an expression body has none", "int f(int x) => x + 1;\n", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := fingerprintOf(t, "f", testCase.content).Statements; got != testCase.want {
				t.Fatalf("Statements = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestHelperFingerprint_OnlyPlainFunctions(t *testing.T) {
	t.Parallel()

	const content = "class C {\n  C() {\n    a();\n  }\n  int get v {\n    return 1;\n  }\n" +
		"  int run() {\n    return 1;\n  }\n}\n"
	file := summarizeInline(t, map[string]string{"lib/a.dart": content})["lib/a.dart"]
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

func TestHelperFingerprint_IsSha256Hex(t *testing.T) {
	t.Parallel()

	const sha256HexLen = 64
	got := fingerprintOf(t, "f", "int f(int x) {\n  return x + 1;\n}\n").Fingerprint
	if len(got) != sha256HexLen {
		t.Fatalf("Fingerprint = %q, want %d hex characters", got, sha256HexLen)
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Fatalf("Fingerprint = %q is not hex: %v", got, err)
	}
}
