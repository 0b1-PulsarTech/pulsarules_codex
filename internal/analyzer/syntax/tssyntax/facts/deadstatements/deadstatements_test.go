package deadstatements

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestLeaving(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		kind      ast.Kind
		wantKind  syntax.ExitKind
		wantToken string
	}{
		{
			name:      "return",
			kind:      ast.KindReturnStatement,
			wantKind:  syntax.ExitReturn,
			wantToken: "return",
		},
		{
			name:      "throw",
			kind:      ast.KindThrowStatement,
			wantKind:  syntax.ExitPanic,
			wantToken: "throw",
		},
		{
			name:      "break",
			kind:      ast.KindBreakStatement,
			wantKind:  syntax.ExitBranch,
			wantToken: "break",
		},
		{
			name:      "continue",
			kind:      ast.KindContinueStatement,
			wantKind:  syntax.ExitBranch,
			wantToken: "continue",
		},
		{name: "loop", kind: ast.KindForStatement},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			gotKind, gotToken := Leaving(testCase.kind)
			if gotKind != testCase.wantKind || gotToken != testCase.wantToken {
				t.Fatalf(
					"Leaving() = %q, %q, want %q, %q",
					gotKind, gotToken, testCase.wantKind, testCase.wantToken,
				)
			}
		})
	}
}

func collect(t *testing.T, kind core.ScriptKind, text string) []syntax.DeadStatement {
	t.Helper()

	root := tsparse.Parse(text, kind)
	if got := tsparse.FirstError(root, text); got != "" {
		t.Fatalf("parse: %s", got)
	}
	return Collect(root, text)
}

func deadAt(line, exitLine int, kind syntax.ExitKind, token string) syntax.DeadStatement {
	return syntax.DeadStatement{
		Line: line,
		Exit: syntax.Exit{Line: exitLine, Kind: kind, Token: token},
	}
}

type deadCase struct {
	name string
	text string
	want []syntax.DeadStatement
}

func sharedCases() []deadCase {
	return slices.Concat(
		sharedExitCases(),
		sharedHoistCases(),
		sharedCommentCases(),
		sharedBlockCases(),
		sharedModuleCases(),
	)
}

func sharedExitCases() []deadCase {
	return []deadCase{
		{
			name: "return then call",
			text: "function run(total) {\n" +
				"  return total;\n" +
				"  audit(total);\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "throw then call",
			text: "function run(failure) {\n" +
				"  throw failure;\n" +
				"  log(failure);\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitPanic, "throw")},
		},
		{
			name: "continue then call",
			text: "function run(on, item) {\n" +
				"  while (on) {\n" +
				"    continue;\n" +
				"    log(item);\n" +
				"  }\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(4, 3, syntax.ExitBranch, "continue")},
		},
		{
			name: "break then call",
			text: "function run(on, item) {\n" +
				"  while (on) {\n" +
				"    break;\n" +
				"    log(item);\n" +
				"  }\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(4, 3, syntax.ExitBranch, "break")},
		},
		{
			name: "return ends statement at newline",
			text: "function run() {\n" +
				"  return\n" +
				"  1;\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "class does not hoist",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  class Late {}\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "case throw then call",
			text: "function run(x, failure) {\n" +
				"  switch (x) {\n" +
				"    case 'b':\n" +
				"      throw failure;\n" +
				"      log(failure);\n" +
				"  }\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(5, 4, syntax.ExitPanic, "throw")},
		},
		{
			name: "default throw then call",
			text: "function run(x, failure) {\n" +
				"  switch (x) {\n" +
				"    default:\n" +
				"      throw failure;\n" +
				"      log(failure);\n" +
				"  }\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(5, 4, syntax.ExitPanic, "throw")},
		},
		{
			name: "two statements after return report the first",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  log(1);\n" +
				"  log(2);\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
	}
}

func sharedHoistCases() []deadCase {
	return []deadCase{
		{
			name: "hoisted function after return",
			text: "function run() {\n" +
				"  return helper();\n" +
				"  function helper() {}\n" +
				"}\n",
		},
		{
			name: "call after hoisted function",
			text: "function run() {\n" +
				"  return helper();\n" +
				"  function helper() {}\n" +
				"  log();\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(4, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "uninitialized var hoists",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  var late;\n" +
				"}\n",
		},
		{
			name: "initialized var runs",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  var late = 2;\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "empty statement is calm",
			text: "function run() {\n" +
				"  return 1;;\n" +
				"}\n",
		},
		{
			name: "break directly in case is calm",
			text: "function run(x) {\n" +
				"  switch (x) {\n" +
				"    case 'a':\n" +
				"      return 1;\n" +
				"      break;\n" +
				"  }\n" +
				"}\n",
		},
		{
			name: "break directly in default is calm",
			text: "function run(x) {\n" +
				"  switch (x) {\n" +
				"    default:\n" +
				"      return 1;\n" +
				"      break;\n" +
				"  }\n" +
				"}\n",
		},
	}
}

func sharedModuleCases() []deadCase {
	return []deadCase{
		{
			name: "import still loads after a module throw",
			text: "throw failure;\n" +
				"import './setup';\n",
		},
		{
			name: "export list after a module throw is calm",
			text: "throw failure;\n" +
				"export {};\n",
		},
		{
			name: "re-export still loads after a module throw",
			text: "throw failure;\n" +
				"export * from './entry';\n",
		},
		{
			name: "call after an export list",
			text: "throw failure;\n" +
				"export {};\n" +
				"log(failure);\n",
			want: []syntax.DeadStatement{deadAt(3, 1, syntax.ExitPanic, "throw")},
		},
	}
}

func sharedCommentCases() []deadCase {
	return []deadCase{
		{
			name: "comment after return is calm",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  // note\n" +
				"}\n",
		},
		{
			name: "comment between return and call",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  // note\n" +
				"  log();\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(4, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "block comment between return and call",
			text: "function run() {\n" +
				"  return 1; /* note */\n" +
				"  log();\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "if else exits then call",
			text: "function run(on) {\n" +
				"  if (on) { return 1 } else { return 2 }\n" +
				"  log();\n" +
				"}\n",
		},
		{
			name: "single line if exits then call",
			text: "function run(on) {\n" +
				"  if (on) return 1;\n" +
				"  log();\n" +
				"}\n",
		},
	}
}

func sharedBlockCases() []deadCase {
	return []deadCase{
		{
			name: "bare block after return",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  { log(1); }\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "top level throw then call",
			text: "throw failure;\n" +
				"log(failure);\n",
			want: []syntax.DeadStatement{deadAt(2, 1, syntax.ExitPanic, "throw")},
		},
		{
			name: "two dead blocks",
			text: "function first() {\n" +
				"  return 1;\n" +
				"  log(1);\n" +
				"}\n" +
				"function second() {\n" +
				"  return 2;\n" +
				"  log(2);\n" +
				"}\n",
			want: []syntax.DeadStatement{
				deadAt(3, 2, syntax.ExitReturn, "return"),
				deadAt(7, 6, syntax.ExitReturn, "return"),
			},
		},
		{
			name: "dead nested in if",
			text: "function run(on) {\n" +
				"  if (on) {\n" +
				"    return 1;\n" +
				"    log(1);\n" +
				"  }\n" +
				"  log(2);\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(4, 3, syntax.ExitReturn, "return")},
		},
	}
}

func TestCollect(t *testing.T) {
	t.Parallel()

	for _, testCase := range sharedCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, core.ScriptKindTS, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("DeadStatements = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_JavaScript(t *testing.T) {
	t.Parallel()

	for _, testCase := range sharedCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, core.ScriptKindJS, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("DeadStatements = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCollect_TypeScriptOnly(t *testing.T) {
	t.Parallel()

	testCases := []deadCase{
		{
			name: "type alias is calm",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  type Local = string;\n" +
				"}\n",
		},
		{
			name: "interface is calm",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  interface Local {}\n" +
				"}\n",
		},
		{
			name: "ambient declaration is calm",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  declare const late: number;\n" +
				"}\n",
		},
		{
			name: "const enum is inlined where it is used",
			text: "function run() {\n" +
				"  return Mode.On;\n" +
				"  const enum Mode { Off, On }\n" +
				"}\n",
		},
		{
			name: "plain enum does not hoist its value",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  enum Mode { Off, On }\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "types-only namespace is calm",
			text: "throw failure;\n" +
				"namespace Types { export interface Local {} }\n",
		},
		{
			name: "namespace with a value runs",
			text: "throw failure;\n" +
				"namespace Values { export const late = 1; }\n",
			want: []syntax.DeadStatement{deadAt(2, 1, syntax.ExitPanic, "throw")},
		},
		{
			name: "type alias before call",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  type Local = string;\n" +
				"  log();\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(4, 2, syntax.ExitReturn, "return")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, core.ScriptKindTS, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("DeadStatements = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
