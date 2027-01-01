package mirroredif

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
)

type mirrorCase struct {
	name, path, source string
	want               []finding.Finding
}

func reminder(path string, line int, difference, suggestion string) []finding.Finding {
	const differs = "both sides of this if are the same statement and differ only in "
	reporter := finding.NewReporter(ID, finding.SeverityReminder, finding.CatAST)
	return []finding.Finding{reporter.At(path, line, differs+difference, suggestion)}
}

func mirrorCases() []mirrorCase {
	const goLabel = "package a\n\nfunc label(isOn bool) string {\n\tvar text string\n" +
		"\tif isOn {\n\t\ttext = \"a\"\n\t} else {\n\t\ttext = \"b\"\n\t}\n\treturn text\n}\n"
	const script = "export function label(isOn) {\n  let text;\n  if (isOn) {\n" +
		"    text = 'a';\n  } else {\n    text = 'b';\n  }\n  return text;\n}\n"
	const chosen = "write the assignment once with isOn ? 'a' : 'b'"
	return []mirrorCase{
		{
			name: "go gets the default form", path: "a/a.go", source: goLabel,
			want: reminder(
				"a/a.go", 7, `"a" and "b"`,
				`set text = "b" before the if and keep only text = "a" inside it`,
			),
		},
		{
			name: "go stays quiet where the short form allocates", path: "a/b.go",
			source: "package a\n\nfunc say(isOn bool) {\n\tif isOn {\n\t\tshow(\"a\")\n" +
				"\t} else {\n\t\tshow(\"b\")\n\t}\n}\n\nfunc show(any) {}\n",
		},
		{
			name: "typescript gets a conditional", path: "src/a.ts", source: script,
			want: reminder("src/a.ts", 5, `'a' and 'b'`, chosen),
		},
		{
			name: "typescript stays quiet where the condition narrows", path: "src/b.ts",
			source: "export function add(row: Row, yes: Row[], no: Row[]) {\n" +
				"  if (row.kind === 'a') {\n    yes.push(row);\n  } else {\n" +
				"    no.push(row);\n  }\n}\n",
		},
		{
			name: "javascript gets a conditional", path: "src/a.js", source: script,
			want: reminder("src/a.js", 5, `'a' and 'b'`, chosen),
		},
		{
			name: "javascript keeps spread arguments apart", path: "src/b.js",
			source: "export function go(isOn, left, right) {\n  if (isOn) {\n" +
				"    run(...left);\n  } else {\n    run(...right);\n  }\n}\n",
		},
		{
			name: "python gets a conditional", path: "src/a.py",
			source: "def label(is_on):\n    if is_on:\n        text = 'a'\n    else:\n" +
				"        text = 'b'\n    return text\n",
			want: reminder(
				"src/a.py", 4, `'a' and 'b'`,
				"write the assignment once with 'a' if is_on else 'b'",
			),
		},
		{
			name: "python keeps the if a type checker reads", path: "src/b.py",
			source: "if TYPE_CHECKING:\n    base = One\nelse:\n    base = make()\n",
		},
		{
			name: "svelte reads its script", path: "src/a.svelte",
			source: "<script lang=\"ts\">\n  if (isOn) {\n    text = 'a';\n" +
				"  } else {\n    text = 'b';\n  }\n</script>\n",
			want: reminder("src/a.svelte", 4, `'a' and 'b'`, chosen),
		},
		{
			name: "svelte markup is not read", path: "src/b.svelte",
			source: "{#if isOn}\n  <p class=\"a\">x</p>\n{:else}\n  <p class=\"b\">x</p>\n{/if}\n",
		},
		{
			name: "a test file is judged", path: "src/a.test.ts", source: script,
			want: reminder("src/a.test.ts", 5, `'a' and 'b'`, chosen),
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range mirrorCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.source})
			got := NewAnalyzer().Analyze(ctx)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Analyze = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Quiet(t *testing.T) {
	t.Parallel()

	const source = "def label(is_on):\n    if is_on:\n        text = 'a'\n    else:\n" +
		"        text = 'b'\n"
	testCases := []struct {
		name    string
		prepare func(ctx *pass.Context)
	}{
		{name: "a generated file", prepare: func(ctx *pass.Context) {
			ctx.ChangedFiles[0].Generated = true
		}},
		{name: "a file where every else is forbidden", prepare: func(ctx *pass.Context) {
			ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
				"control-flow": {Enabled: true, Params: pass.ParamSet{"forbid_else": true}},
			}}
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"src/a.py": source})
			testCase.prepare(ctx)
			if got := NewAnalyzer().Analyze(ctx); len(got) != 0 {
				t.Errorf("Analyze = %+v, want none", got)
			}
		})
	}
}

func sourceOf(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

type keptCase struct{ name, path, source, want string }

func TestAnalyze_KeepsGoBehavior(t *testing.T) {
	t.Parallel()

	assertSuggestions(t, []keptCase{
		{
			name: "go init reads the target", path: "a/a.go",
			source: sourceOf("package a", "", "func pick(path string) string {",
				"\tif ok := check(path); ok {", "\t\tpath = \"x\"", "\t} else {",
				"\t\tpath = \"y\"", "\t}", "\treturn path", "}"),
		},
		{
			name: "go condition may replace the channel", path: "a/b.go",
			source: sourceOf("package a", "", "func (hub *hub) say() int {",
				"\tif hub.rotate() {", "\t\thub.first <- 1", "\t} else {",
				"\t\thub.second <- 1", "\t}", "\treturn 0", "}"),
		},
		{
			name: "go channels of two types", path: "a/c.go",
			source: sourceOf("package a", "",
				"func say(isOn bool, out chan<- int, both chan int) int {", "\tif isOn {",
				"\t\tout <- 1", "\t} else {", "\t\tboth <- 1", "\t}", "\treturn 0", "}"),
		},
		{
			name: "go writes two targets", path: "a/d.go",
			source: sourceOf("package a", "", "func two(isOn bool) (left, right string) {",
				"\tif isOn {", "\t\tleft = \"x\"", "\t\tright = \"x\"", "\t} else {",
				"\t\tleft = \"y\"", "\t\tright = \"y\"", "\t}", "\treturn left, right", "}"),
		},
		{
			name: "go field may have its own boolean type",
			path: "a/e.go",
			source: sourceOf("package a", "", "func (hub *hub) set(isOn bool) int {",
				"\tif isOn {", "\t\thub.flag = true", "\t} else {", "\t\thub.flag = false",
				"\t}", "\treturn 0", "}"),
			want: "assign the condition itself, converted to the type of hub.flag when it is not bool",
		},
		{
			name: "go a call may replace a package channel", path: "a/f.go",
			source: sourceOf("package a", "", "var spare chan int", "",
				"func say(out chan int) int {", "\tif swap() {", "\t\tout <- 1", "\t} else {",
				"\t\tspare <- 1", "\t}", "\treturn 0", "}"),
		},
		{
			name: "go a receive may replace a package channel", path: "a/g.go",
			source: sourceOf("package a", "", "var spare chan int", "",
				"func say(out chan int, ready chan bool) int {", "\tif <-ready {", "\t\tout <- 1",
				"\t} else {", "\t\tspare <- 1", "\t}", "\treturn 0", "}"),
		},
		{
			name: "go init replaces the local channel", path: "a/h.go",
			source: sourceOf("package a", "", "func say(out, spare chan int) int {",
				"\tif spare = next(); out != nil {", "\t\tout <- 1", "\t} else {",
				"\t\tspare <- 1", "\t}", "\treturn 0", "}"),
		},
	})
}

func TestAnalyze_KeepsOrder(t *testing.T) {
	t.Parallel()

	const literalFirst = "name the value first under a name new to the function, value = "
	const thenOnce = ", and write the statements once"
	assertSuggestions(t, []keptCase{
		{
			name: "a call may replace the method", path: "src/a.js",
			source: "if (box.swap()) box.write(1); else box.write(2);\n",
			want:   literalFirst + "box.swap() ? 1 : 2" + thenOnce,
		},
		{
			name: "a compound write reads its target first", path: "src/b.js",
			source: "if (bump()) total += 1; else total += 2;\n",
			want:   literalFirst + "bump() ? 1 : 2" + thenOnce,
		},
		{
			name: "a call may replace the object written", path: "src/c.js",
			source: "if (reset()) box.total = 1; else box.total = 2;\n",
			want:   literalFirst + "reset() ? 1 : 2" + thenOnce,
		},
		{
			name: "a getter runs before a plain condition", path: "src/d.js",
			source: "if (flag) put(holder.value, 1); else put(holder.value, 2);\n",
			want:   literalFirst + "flag ? 1 : 2" + thenOnce,
		},
		{
			name: "a getter condition may replace an argument", path: "src/e.js",
			source: "if (holder.ready) put(cur, one); else put(cur, two);\n",
		},
		{
			name: "one difference written twice", path: "src/a.py",
			source: "if next_flag():\n    grid[1] = 1\nelse:\n    grid[2] = 2\n",
			want:   literalFirst + "1 if next_flag() else 2" + thenOnce,
		},
		{
			name: "this cannot be replaced", path: "src/f.js",
			source: "if (size > 0) this.name = 'a'; else this.name = 'b';\n",
			want:   "write the assignment once with size > 0 ? 'a' : 'b'",
		},
		{
			name: "an earlier argument may replace the object", path: "src/g.js",
			source: "if (isOn) put(swap(), one.x); else put(swap(), two.x);\n",
		},
		{
			name: "an unchanged statement may replace the object", path: "src/h.js",
			source: "if (isOn) { reconnect(); first.send(x); } " +
				"else { reconnect(); second.send(x); }\n",
		},
		{
			name: "an operator runs before a plain condition", path: "src/c.py",
			source: "if is_on:\n    put(total + extra, one)\n" +
				"else:\n    put(total + extra, two)\n",
		},
		{
			name: "a named argument runs nothing", path: "src/d.py",
			source: "if row is None:\n    put(key=name, size=one)\n" +
				"else:\n    put(key=name, size=two)\n",
			want: "write the call once with one if row is None else two as the argument",
		},
		{
			name: "an identity test runs nothing", path: "src/e.py",
			source: "if row is not None:\n    put(1)\nelse:\n    put(2)\n",
			want:   "write the call once with 1 if row is not None else 2 as the argument",
		},
		{
			name: "a negation runs nothing", path: "src/i.js",
			source: "if (!done) send(1); else send(2);\n",
			want:   "write the call once with !done ? 1 : 2 as the argument",
		},
		{
			name: "a value may repeat the name of its field", path: "src/f.py",
			source: "if check():\n    box.size = size\nelse:\n    box.size = None\n",
			want:   "write the assignment once with size if check() else None",
		},
		{
			name: "a python comparison may be overloaded", path: "src/g.py",
			source: "if is_on:\n    put(left == right, one)\nelse:\n    put(left == right, two)\n",
		},
		{
			name: "a python f-string is no literal", path: "src/b.py",
			source: "if is_on:\n    log()\n    x = f\"{count}\"\nelse:\n    log()\n" +
				"    x = f\"{other}\"\n",
		},
	})
}

func TestAnalyze_KeepsBehavior(t *testing.T) {
	t.Parallel()

	assertSuggestions(t, []keptCase{
		{
			name:   "a statement before the choice runs after the condition",
			path:   "src/a.js",
			source: "if (state.open) { state.toggle(); emit('a'); } else { state.toggle(); emit('b'); }\n",
			want:   "name the value first under a name new to the function, value = state.open ? 'a' : 'b', and write the statements once",
		},
		{
			name:   "an earlier argument that runs code",
			path:   "src/b.js",
			source: "if (isOn) put(next(), 1); else put(next(), 2);\n",
			want:   "name the value first under a name new to the function, value = isOn ? 1 : 2, and write the statements once",
		},
		{
			name:   "a condition that may replace the written object",
			path:   "src/c.js",
			source: "if (box.advance()) box.cur.total = 1; else box.cur.total = 2;\n",
			want:   "name the value first under a name new to the function, value = box.advance() ? 1 : 2, and write the statements once",
		},
		{
			name:   "a boolean written after a condition with a call",
			path:   "src/d.js",
			source: "if (box.advance()) box.cur.isOn = true; else box.cur.isOn = false;\n",
			want: "name the value first under a name new to the function, value = the condition, as a boolean, and write the " +
				"statements once",
		},
		{
			name: "python evaluates the assigned value first", path: "src/a.py",
			source: "if box.advance():\n    box.cur.total = 1\nelse:\n    box.cur.total = 2\n",
			want:   "write the assignment once with 1 if box.advance() else 2",
		},
		{
			name:   "python reads the target of an update first",
			path:   "src/b.py",
			source: "if box.advance():\n    box.total += 1\nelse:\n    box.total += 2\n",
			want:   "name the value first under a name new to the function, value = 1 if box.advance() else 2, and write the statements once",
		},
		{
			name:   "two assignments of one value",
			path:   "src/c.py",
			source: "if is_on:\n    a.size = 1\n    b.size = 1\nelse:\n    a.size = 2\n    b.size = 2\n",
		},
		{
			name: "an object replaced by its second statement", path: "src/d.py",
			source: "if is_on:\n    first.append(x)\n    first = []\nelse:\n" +
				"    second.append(x)\n    second = []\n",
		},
		{
			name:   "a member an earlier statement may replace",
			path:   "src/e.js",
			source: "if (isOn) { box.reset(); box.a.push(1); } else { box.reset(); box.b.push(1); }\n",
		},
		{
			name: "a python slice is no value", path: "src/e.py",
			source: "if is_on:\n    run(row[1:size])\nelse:\n    run(row[1:])\n",
		},
		{
			name: "python indexes that differ twice", path: "src/f.py",
			source: "if is_on:\n    run(row[a, 1])\nelse:\n    run(row[b, 2])\n",
			want:   "write the call once with row[a, 1] if is_on else row[b, 2] as the argument",
		},
		{
			name: "an enum member narrows", path: "src/a.ts",
			source: "if (row.kind === Kind.A) as.push(row); else bs.push(row);\n",
		},
		{
			name: "calls with their own type arguments", path: "src/b.ts",
			source: "if (isOn) box.add<A>(1); else box.add<B>(2);\n",
		},
	})
}

func assertSuggestions(t *testing.T, testCases []keptCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.source})
			got := ""
			for _, found := range NewAnalyzer().Analyze(ctx) {
				got += found.Suggestion
			}
			if got != testCase.want {
				t.Errorf("suggestion = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not installed")
	}
	testCases := []mirrorCase{
		{
			name: "dart gets a conditional", path: "lib/src/a.dart",
			source: "void send(Sink sink, bool isOn) {\n  if (isOn) {\n    sink.write('a');\n" +
				"  } else {\n    sink.write('b');\n  }\n}\n",
			want: reminder(
				"lib/src/a.dart", 4, `'a' and 'b'`,
				"write the call once with isOn ? 'a' : 'b' as the argument",
			),
		},
		{
			name: "dart stays quiet where the condition narrows", path: "lib/src/b.dart",
			source: "void add(Object value, List<A> yes, List<Object> no) {\n" +
				"  if (value != null) {\n    yes.add(value);\n  } else {\n    no.add(value);\n" +
				"  }\n}\n",
		},
		{
			name:   "dart classes are not values",
			path:   "lib/src/c.dart",
			source: "void go(bool isOn) { if (isOn) { Web.start(1); } else { Native.start(1); } }\n",
		},
		{
			name: "dart import prefixes are not values", path: "lib/src/d.dart",
			source: "import 'a.dart' as a;\nimport 'b.dart' as b;\n" +
				"void go(bool isOn) { if (isOn) { a.start(1); } else { b.start(1); } }\n",
		},
		{
			name: "dart calls with their own type arguments", path: "lib/src/e.dart",
			source: "void go(bool isOn) { if (isOn) { make<int>(1); } else { make<num>(2); } }\n",
		},
		{
			name: "dart interpolation in joined strings is no literal", path: "lib/src/f.dart",
			source: "void go(bool isOn, int count) { if (isOn) { log(); say('a' '$count'); } " +
				"else { log(); say('b' '$count'); } }\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cache := syntax.NewCache(
				[]syntax.Provider{dartsyntax.New()},
				syntax.Corpus{
					Sources: []syntax.Source{
						{Path: testCase.path, Content: []byte(testCase.source)},
					},
					Read:   func(string) ([]byte, bool) { return []byte(testCase.source), true },
					Module: func() string { return "" },
				},
			)
			if _, ok := cache.Get(testCase.path); !ok {
				t.Skip("dart helper cannot be built here")
			}
			ctx := &pass.Context{
				Syntax:       cache,
				ChangedFiles: []pass.FileChange{{Path: testCase.path, Extension: ".dart"}},
			}
			if got := NewAnalyzer().Analyze(ctx); !slices.Equal(got, testCase.want) {
				t.Errorf("Analyze = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	got := Describe()
	type listing struct{ id, severity, rule string }
	want := listing{id: ID, severity: "reminder", rule: "minimalism"}
	if listed := (listing{id: got.ID, severity: got.Severity, rule: got.Rule}); listed != want {
		t.Errorf("Describe = %+v, want %+v", listed, want)
	}
}
