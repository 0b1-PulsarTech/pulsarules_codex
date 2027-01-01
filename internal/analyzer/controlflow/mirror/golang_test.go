package mirror

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	exitContinue = "end the if with continue and leave the else body after it"
)

type goCase struct {
	name        string
	then, other syntax.Part
	condition   syntax.Part
	types       map[string]string
	leave       syntax.ExitKind
	binds       []string
	want        string
}

func goSuggestion(testCase goCase) string {
	twin := pair(testCase.then, testCase.other)
	if testCase.condition.Text != "" {
		twin.Condition = testCase.condition
	}
	twin.Types, twin.Leave, twin.Binds = testCase.types, testCase.leave, testCase.binds
	advice, _ := Advise(language.Go, twin)
	return advice.Suggestion
}

func warnCases() []goCase {
	return slices.Concat(exitCases(), formCases())
}

func exitCases() []goCase {
	const exitReturn = "end the if with return and leave the else body after it"

	node := map[string]string{"f": "*node", "v": "int"}
	slices := map[string]string{"a": "[]int", "b": "[]int"}
	maps := map[string]string{"m": "map[string]int", "n": "map[string]int"}
	found := member(name("f"), "a")
	rest := member(name("f"), "b")
	return []goCase{
		{
			name: "two fields of a pointer at the end of a loop",
			then: appendTo(found, name("v")), other: appendTo(rest, name("v")),
			types: node, leave: syntax.ExitLoop, want: exitContinue,
		},
		{
			name: "two fields of a pointer at the end of a function",
			then: appendTo(found, name("v")), other: appendTo(rest, name("v")),
			types: node, leave: syntax.ExitReturn, want: exitReturn,
		},
		{
			name:  "two local slices",
			then:  appendTo(name("a"), name("v")),
			other: appendTo(name("b"), name("v")),
			types: slices, leave: syntax.ExitLoop, want: exitContinue,
		},
		{
			name: "two fields assigned one value",
			then: set(found, name("v")), other: set(rest, name("v")),
			types: node, leave: syntax.ExitReturn, want: exitReturn,
		},
		{
			name: "two counters that are fields",
			then: step(found), other: step(rest),
			types: node, leave: syntax.ExitLoop, want: exitContinue,
		},
		{
			name:  "two maps",
			then:  set(index(name("m"), text("a")), number("1")),
			other: set(index(name("n"), text("a")), number("1")),
			types: maps, leave: syntax.ExitLoop, want: exitContinue,
		},
		{
			name:  "two keys of a map",
			then:  step(index(name("m"), text("a"))),
			other: step(index(name("m"), text("b"))),
			types: maps, leave: syntax.ExitLoop, want: exitContinue,
		},
		{
			name:  "one field of two pointers",
			then:  call(member(name("x"), "add"), number("1")),
			other: call(member(name("y"), "add"), number("1")),
			types: map[string]string{"x": "*node", "y": "*node"},
			leave: syntax.ExitReturn, want: exitReturn,
		},
	}
}

func formCases() []goCase {
	const exitReturn = "end the if with return and leave the else body after it"

	mode := member(name("cfg"), "mode")
	return []goCase{
		{
			name: "a local text takes its default first",
			then: set(name("s"), text("x")), other: set(name("s"), text("y")),
			types: map[string]string{"s": "string"},
			want:  `set s = "y" before the if and keep only s = "x" inside it`,
		},
		{
			name: "a local number takes a default after a call",
			then: set(name("n"), call(name("size"))), other: set(name("n"), number("0")),
			types: map[string]string{"n": "int"},
			want:  "set n = 0 before the if and keep only n = size() inside it",
		},
		{
			name:  "a local float",
			then:  set(name("n"), literal("float", "2.5")),
			other: set(name("n"), number("1")),
			types: map[string]string{"n": "float64"},
			want:  "set n = 1 before the if and keep only n = 2.5 inside it",
		},
		{
			name: "two texts written to a field",
			then: set(mode, text("x")), other: set(mode, text("y")),
			want: `start a local of that type at "y", change it to "x" inside the if, ` +
				"and write cfg.mode once",
		},
		{
			name:  "two texts written to an index",
			then:  set(index(name("m"), name("k")), text("x")),
			other: set(index(name("m"), name("k")), text("y")),
			want: `start a local of that type at "y", change it to "x" inside the if, ` +
				"and write m[k] once",
		},
		{
			name: "true and false",
			then: set(
				name("ok"),
				literal("", "true"),
			),
			other:     set(name("ok"), literal("", "false")),
			condition: operator(">", name("n"), number("0")),
			want:      "assign the condition itself, as a boolean",
		},
		{
			name:  "false and true on a field",
			then:  set(mode, literal("", "false")),
			other: set(mode, literal("", "true")),
			want:  "assign the negated condition, converted to the type of cfg.mode when it is not bool",
		},
		{
			name:  "an appended text",
			then:  appendTo(name("a"), text("x")),
			other: appendTo(name("a"), text("y")),
			types: map[string]string{"a": "[]string"},
			want:  `name the item once: start it at "y", change it to "x" inside the if, and append it once`,
		},
		{
			name:  "a long appended text is described",
			then:  appendTo(name("a"), text("the first of two words far too long to show")),
			other: appendTo(name("a"), text("y")),
			types: map[string]string{"a": "[]string"},
			want: `name the item once: start it at "y", change it to the long literal of the ` +
				"if side inside the if, and append it once",
		},
		{
			name:  "an appended number after another item",
			then:  appendTo(name("a"), name("v"), number("1")),
			other: appendTo(name("a"), name("v"), number("2")),
			types: map[string]string{"a": "[]int"},
			want:  "name the item once: start it at 2, change it to 1 inside the if, and append it once",
		},
		{
			name:  "two channels of one owner",
			then:  send(member(name("n"), "ch"), number("1")),
			other: send(member(name("n"), "ch2"), number("1")),
			want: "start with target := n.ch2, a name new to the function, set target = n.ch inside the if, " +
				"and send to target once",
		},
		{
			name:  "a package variable only gets the exit",
			then:  set(name("Total"), number("64")),
			other: set(name("Total"), number("32")),
			leave: syntax.ExitReturn, want: exitReturn,
		},
		{
			name: "a default of nil only gets the exit",
			then: set(
				name("err"),
				call(name("flush")),
			),
			other: set(name("err"), literal("", "nil")),
			types: map[string]string{"err": "error"},
			leave: syntax.ExitLoop,
			want:  exitContinue,
		},
		{
			name:  "one element of a slice",
			then:  set(index(name("buf"), name("i")), number("1")),
			other: set(index(name("buf"), name("i")), number("0")),
			types: map[string]string{"buf": "[]int"},
			leave: syntax.ExitLoop, want: exitContinue,
		},
	}
}

func silentTargetCases() []goCase {
	node := map[string]string{"f": "*node", "v": "int", "x": "*node", "y": "*node"}
	maps := map[string]string{"m": "map[string]int", "n": "map[string]int"}
	counters := map[string]string{"seen": "int", "missed": "int"}
	found := member(name("f"), "a")
	rest := member(name("f"), "b")
	return []goCase{
		{
			name: "two fields with code after the if",
			then: appendTo(found, name("v")), other: appendTo(rest, name("v")), types: node,
		},
		{
			name: "two local slices with code after the if",
			then: appendTo(name("a"), name("v")), other: appendTo(name("b"), name("v")),
		},
		{
			name:  "two maps with code after the if",
			then:  set(index(name("m"), text("a")), number("1")),
			other: set(index(name("n"), text("a")), number("1")),
			types: maps,
		},
		{
			name:  "two pointers with code after the if",
			then:  set(member(name("x"), "name"), text("a")),
			other: set(member(name("y"), "name"), text("a")),
			types: node,
		},
		{
			name:  "two keys with code after the if",
			then:  step(index(name("m"), text("a"))),
			other: step(index(name("m"), text("b"))),
			types: maps,
		},
		{
			name:  "a key that would be boxed",
			then:  step(index(name("m"), text("a"))),
			other: step(index(name("m"), text("b"))),
			types: map[string]string{"m": "map[any]int"},
			leave: syntax.ExitLoop,
		},
		{
			name:  "two values that are not pointers",
			then:  call(member(name("x"), "add")),
			other: call(member(name("y"), "add")),
			types: map[string]string{"x": "node", "y": "node"},
			leave: syntax.ExitLoop,
		},
		{
			name: "two local counters",
			then: step(name("seen")), other: step(name("missed")),
			types: counters, leave: syntax.ExitLoop,
		},
		{
			name: "a condition that reads the target",
			then: set(found, name("v")), other: set(rest, name("v")),
			condition: found, types: node, leave: syntax.ExitLoop,
		},
		{
			name: "a name only the if sees",
			then: appendTo(found, name("v")), other: appendTo(rest, name("v")),
			types: node, binds: []string{"v"}, leave: syntax.ExitLoop,
		},
	}
}

func silentValueCases() []goCase {
	mode := member(name("cfg"), "mode")
	bytes := map[string]string{"c": "byte", "ok": "bool", "n": "int", "s": "string"}
	first := member(name("p"), "first")
	return []goCase{
		{
			name:  "a target written over two lines",
			then:  set(index(name("m"), literal("string", "`p\nq`")), text("x")),
			other: set(index(name("m"), literal("string", "`p\nq`")), text("y")),
		},
		{
			name: "a pointer default by name",
			then: set(name("p"), name("left")), other: set(name("p"), name("right")),
			types: map[string]string{"p": "*node"}, leave: syntax.ExitLoop,
		},
		{
			name: "a default of nil with code after the if",
			then: set(
				name("err"),
				call(name("flush")),
			),
			other: set(name("err"), literal("", "nil")),
			types: map[string]string{"err": "error"},
		},
		{
			name: "a byte",
			then: set(
				name("c"),
				literal("char", "'a'"),
			),
			other: set(name("c"), literal("char", "'b'")),
			types: bytes,
		},
		{
			name: "a byte written as a number",
			then: set(name("c"), number("1")), other: set(name("c"), number("2")), types: bytes,
		},
		{
			name: "a default that is a boolean",
			then: set(
				name("ok"),
				call(name("check")),
			),
			other: set(name("ok"), literal("", "false")),
			types: bytes,
		},
		{
			name:  "a number written to a field",
			then:  set(member(name("op"), "bits"), number("64")),
			other: set(member(name("op"), "bits"), number("32")),
		},
		{
			name: "a package variable with code after the if",
			then: set(name("Total"), number("64")), other: set(name("Total"), number("32")),
		},
		{
			name: "a name that lives in memory",
			then: set(name("s"), text("x")), other: set(name("s"), text("y")),
		},
		{
			name: "a default that is not a literal",
			then: set(name("s"), text("x")), other: set(name("s"), call(name("title"))),
			types: bytes, leave: syntax.ExitLoop,
		},
		{
			name: "a value that reads the target",
			then: set(
				name("n"),
				operator("+", name("n"), number("1")),
			),
			other: set(name("n"), number("0")),
			types: bytes,
			leave: syntax.ExitLoop,
		},
		{
			name:  "a target with a call",
			then:  set(index(name("m"), call(name("next"))), number("1")),
			other: set(index(name("m"), call(name("next"))), number("2")),
			leave: syntax.ExitLoop,
		},
		{
			name: "a condition that reads the owner of the target",
			then: set(mode, text("x")), other: set(mode, text("y")),
			condition: member(name("cfg"), "on"),
		},
		{
			name: "a condition that reads the boolean target",
			then: set(
				name("ok"),
				literal("", "true"),
			),
			other:     set(name("ok"), literal("", "false")),
			condition: name("ok"),
			leave:     syntax.ExitLoop,
		},
		{
			name:      "a default that would dereference what only the else reaches",
			then:      set(first, name("v")),
			other:     set(member(member(name("p"), "last"), "first"), name("v")),
			condition: operator("==", first, literal("", "nil")),
			types:     map[string]string{"p": "*node"}, leave: syntax.ExitReturn,
		},
		{
			name:      "a name only the if sees",
			then:      set(name("n"), name("v")),
			other:     set(name("n"), number("1")),
			condition: name("found"), types: bytes, binds: []string{"v", "found"},
		},
	}
}

func silentArgumentCases() []goCase {
	texts := map[string]string{"a": "[]string", "b": "[]byte", "list": "[]any"}
	spread := func(item string) syntax.Part {
		added := call(name("append"), name("b"), text(item))
		added.Name, added.Text = "...", `append(b, "`+item+`"...)`
		return set(name("b"), added)
	}
	return []goCase{
		{
			name:  "a spread item",
			then:  spread("PM"),
			other: spread("AM"), types: texts,
		},
		{
			name:  "a literal inside a call",
			then:  appendTo(name("a"), call(name("format"), text("x"))),
			other: appendTo(name("a"), call(name("format"), text("y"))),
			types: texts, leave: syntax.ExitLoop,
		},
		{
			name: "an argument of another function",
			then: call(name("show"), text("x")), other: call(name("show"), text("y")),
			leave: syntax.ExitLoop,
		},
		{
			name: "an item of a slice of any",
			then: appendTo(name("list"), text("x")), other: appendTo(name("list"), text("y")),
			types: texts,
		},
		{
			name:  "a byte item",
			then:  appendTo(name("b"), number("1")),
			other: appendTo(name("b"), number("2")), types: texts,
		},
		{
			name:  "an item that is not a literal",
			then:  appendTo(name("a"), name("x")),
			other: appendTo(name("a"), name("y")), types: texts,
		},
		{
			name:  "an item of a slice that is not a local",
			then:  appendTo(name("all"), text("x")),
			other: appendTo(name("all"), text("y")),
		},
	}
}

func TestAdvise_GoForms(t *testing.T) {
	t.Parallel()

	testCases := warnCases()
	testCases = append(testCases, silentTargetCases()...)
	testCases = append(testCases, silentValueCases()...)
	testCases = append(testCases, silentArgumentCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := goSuggestion(testCase); got != testCase.want {
				t.Errorf("Advise suggestion = %q, want %q", got, testCase.want)
			}
		})
	}
}
