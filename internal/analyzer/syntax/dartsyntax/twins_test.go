package dartsyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/syntaxtest"
)

func dartTwins(t *testing.T, statements string) []syntax.Twin {
	t.Helper()

	source := "Future<void> run(dynamic ok, dynamic a, dynamic b) async {\n" + statements + "}\n"
	file := summarizeInline(t, map[string]string{"lib/a.dart": source})["lib/a.dart"]
	if file == nil || file.ParseError != "" {
		t.Fatalf("file = %+v", file)
	}
	return file.Twins
}

func TestCollectTwins(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "one call a side",
			source: "if (ok) {\n  a.write('a');\n} else {\n  a.write('b');\n}\n",
			want:   []string{`2/4 if ok {a.write('a')} else {a.write('b')} binds=[] leave=""`},
		},
		{
			name:   "bare statements",
			source: "if (ok)\n  a = 1;\nelse b = 1;\n",
			want:   []string{`2/4 if ok {a = 1} else {b = 1} binds=[] leave=""`},
		},
		{
			name: "three statements a side",
			source: "if (ok) {\n  a++;\n  await a.run();\n  b += 1;\n} else {\n" +
				"  --b;\n  await b.run();\n  a += 1;\n}\n",
			want: []string{
				`2/6 if ok {a++; await a.run(); b += 1} else {--b; await b.run(); a += 1}` +
					` binds=[] leave=""`,
			},
		},
		{
			name:   "four statements a side are not read",
			source: "if (ok) { a(); a(); a(); a(); } else { b(); b(); b(); b(); }\n",
		},
		{name: "sides of different lengths", source: "if (ok) { a(); a(); } else { b(); }\n"},
		{name: "no else", source: "if (ok) { a(); }\n"},
		{
			name:   "an else if chain is not read",
			source: "if (ok) { a(); } else if (a) { b(); } else { a(); }\n",
		},
		{name: "a pattern case", source: "if (a case final int n) { b(n); } else { b(0); }\n"},
		{
			name:   "awaiting what is not a call",
			source: "if (ok) { await a.first; } else { await a.second; }\n",
		},
		{name: "a declaration", source: "if (ok) { var n = 1; } else { var n = 2; }\n"},
		{name: "a collection element", source: "a = [if (ok) 1 else 2];\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := syntaxtest.Twins(dartTwins(t, testCase.source))
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Twins = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCollectTwins_Parts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		statement string
		want      string
	}{
		{
			name:      "a named argument",
			statement: "await a.run(name: 'x')",
			want: "wrap:await{await a.run(name: 'x')}(call:{a.run(name: 'x')}" +
				"(member:.run{a.run}(name:{a}), wrap:name:{name: 'x'}(literal:{'x'})))",
		},
		{
			name:      "a null aware call",
			statement: "a?.b.run(this.c)",
			want: "call:{a?.b.run(this.c)}(member:.run{a?.b.run}(member:?.b{a?.b}(name:{a})), " +
				"member:.c{this.c}(name:{this}))",
		},
		{
			name:      "an index and operators",
			statement: "a[0] = -b + 1",
			want: "assign:={a[0] = -b + 1}(index:{a[0]}(name:{a}, literal:{0}), " +
				"wrap:+{-b + 1}(wrap:-{-b}(name:{b}), literal:{1}))",
		},
		{
			name:      "what no conditional can hold",
			statement: "a((x) => x, [1], '$b')",
			want: "call:{a((x) => x, [1], '$b')}(name:{a}, fixed:{(x) => x}, " +
				"other:{[1]}, other:{'$b'})",
		},
		{
			name:      "a record",
			statement: "a = (b(), 1)",
			want:      "assign:={a = (b(), 1)}(name:{a}, other:{(b(), 1)})",
		},
		{
			name:      "a cascade",
			statement: "a = b..c()",
			want:      "assign:={a = b..c()}(name:{a}, fixed:{b..c()})",
		},
		{
			name:      "a conditional and a type test",
			statement: "a = (b is int ? b : null)",
			want: "assign:={a = (b is int ? b : null)}(name:{a}, " +
				"choice:{b is int ? b : null})",
		},
		{
			name:      "a type test",
			statement: "a = b is! int",
			want:      "assign:={a = b is! int}(name:{a}, wrap:is{b is! int}(name:{b}))",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := ""
			source := "if (ok) { " + testCase.statement + "; } else { " + testCase.statement + "; }\n"
			if found := dartTwins(t, source); len(found) == 1 {
				got = syntaxtest.Part(found[0].Then[0])
			}
			if got != testCase.want {
				t.Errorf("Twins = %s, want %s", got, testCase.want)
			}
		})
	}
}
