package deadstatements

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestLeaving(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		kind string
		want syntax.Exit
		ok   bool
	}{
		{
			name: "return", kind: "return_statement",
			want: syntax.Exit{Kind: syntax.ExitReturn, Token: "return"}, ok: true,
		},
		{
			name: "raise", kind: "raise_statement",
			want: syntax.Exit{Kind: syntax.ExitPanic, Token: "raise"}, ok: true,
		},
		{
			name: "break", kind: "break_statement",
			want: syntax.Exit{Kind: syntax.ExitBranch, Token: "break"}, ok: true,
		},
		{
			name: "continue", kind: "continue_statement",
			want: syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"}, ok: true,
		},
		{name: "loop", kind: "for_statement"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := Leaving(testCase.kind)
			if ok != testCase.ok || got != testCase.want {
				t.Fatalf("Leaving() = %+v, %v, want %+v, %v", got, ok, testCase.want, testCase.ok)
			}
		})
	}
}

func TestYields(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   bool
	}{
		{name: "yield in body", source: "def run():\n    yield 1\n", want: true},
		{name: "yield after return", source: "def run():\n    return\n    yield 1\n", want: true},
		{name: "plain function", source: "def run():\n    return 1\n"},
		{
			name:   "yield in nested function",
			source: "def run():\n    def inner():\n        yield 1\n    return 1\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := yieldsInFirstBlock(t, testCase.source); got != testCase.want {
				t.Fatalf("Yields() = %v, want %v", got, testCase.want)
			}
		})
	}
}

type pythonCase struct {
	name  string
	lines []string
	want  []syntax.DeadStatement
}

func deadAt(line, exitLine int, kind syntax.ExitKind, token string) syntax.DeadStatement {
	return syntax.DeadStatement{
		Line: line,
		Exit: syntax.Exit{Line: exitLine, Kind: kind, Token: token},
	}
}

func pythonCases() []pythonCase {
	return slices.Concat(pythonExitCases(), pythonCalmCases())
}

func pythonExitCases() []pythonCase {
	return []pythonCase{
		{
			name:  "return then call",
			lines: []string{"def run(total):", "    return total", "    audit(total)"},
			want:  []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name:  "raise then return",
			lines: []string{"def run(failure):", "    raise failure", "    return"},
			want:  []syntax.DeadStatement{deadAt(3, 2, syntax.ExitPanic, "raise")},
		},
		{
			name: "continue then call",
			lines: []string{
				"def run(items):",
				"    for item in items:",
				"        continue",
				"        print(item)",
			},
			want: []syntax.DeadStatement{deadAt(4, 3, syntax.ExitBranch, "continue")},
		},
		{
			name: "break then call",
			lines: []string{
				"def run(items):",
				"    for item in items:",
				"        break",
				"        print(item)",
			},
			want: []syntax.DeadStatement{deadAt(4, 3, syntax.ExitBranch, "break")},
		},
		{
			name: "function definition does not hoist",
			lines: []string{
				"def run():",
				"    return 1",
				"    def late():",
				"        pass",
			},
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "inner function with yield does not calm",
			lines: []string{
				"def run():",
				"    return 1",
				"    def late():",
				"        yield 1",
			},
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "yield in lambda does not calm",
			lines: []string{
				"def run():",
				"    return 1",
				"    late = lambda: (yield 1)",
			},
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "comment between return and call",
			lines: []string{
				"def run():",
				"    return 1",
				"    # note",
				"    log()",
			},
			want: []syntax.DeadStatement{deadAt(4, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "two statements after return report the first",
			lines: []string{
				"def run():",
				"    return 1",
				"    log(1)",
				"    log(2)",
			},
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name:  "module raise then call",
			lines: []string{"raise SystemExit", "log()"},
			want:  []syntax.DeadStatement{deadAt(2, 1, syntax.ExitPanic, "raise")},
		},
	}
}

func pythonCalmCases() []pythonCase {
	return []pythonCase{
		{
			name:  "empty generator",
			lines: []string{"def run():", "    return", "    yield"},
		},
		{
			name:  "abstract generator",
			lines: []string{"def run():", "    raise NotImplementedError", "    yield b\"\""},
		},
		{
			name: "yield after a dead statement",
			lines: []string{
				"def run():",
				"    return",
				"    log()",
				"    yield",
			},
		},
		{
			name:  "comment after return",
			lines: []string{"def run():", "    return 1", "    # note"},
		},
		{
			name:  "return in if then call",
			lines: []string{"def run(on):", "    if on:", "        return 1", "    log()"},
		},
		{
			name:  "return only",
			lines: []string{"def run():", "    return 1"},
		},
		{
			name: "two dead blocks",
			lines: []string{
				"def first():",
				"    return 1",
				"    log(1)",
				"def second():",
				"    return 2",
				"    log(2)",
			},
			want: []syntax.DeadStatement{
				deadAt(3, 2, syntax.ExitReturn, "return"),
				deadAt(6, 5, syntax.ExitReturn, "return"),
			},
		},
	}
}

func collect(t *testing.T, lines ...string) []syntax.DeadStatement {
	t.Helper()

	source := []byte(strings.Join(lines, "\n") + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	return Collect(tree.RootNode(), lang, source)
}

func TestCollect(t *testing.T) {
	t.Parallel()

	for _, testCase := range pythonCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("DeadStatements = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func yieldsInFirstBlock(t *testing.T, source string) bool {
	t.Helper()

	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict([]byte(source))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	block := firstNodeOfType(t, tree.RootNode(), lang, "block")
	return Yields(block, lang)
}

func firstNodeOfType(t *testing.T, node *ts.Node, lang *ts.Language, kind string) *ts.Node {
	t.Helper()

	if node.Type(lang) == kind {
		return node
	}
	for idx := range node.NamedChildCount() {
		if found := firstNodeOfType(t, node.NamedChild(idx), lang, kind); found != nil {
			return found
		}
	}
	return nil
}
