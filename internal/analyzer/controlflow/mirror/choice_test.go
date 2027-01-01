package mirror

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func method(owner syntax.Part, field string, arguments ...syntax.Part) syntax.Part {
	return call(member(owner, field), arguments...)
}

func ternary(value string) syntax.Part {
	return syntax.Part{Kind: syntax.PartChoice, Text: value}
}

func fixed(value string) syntax.Part {
	return syntax.Part{Kind: syntax.PartFixed, Text: value}
}

type choiceCase struct {
	name string
	lang language.ID
	twin syntax.Twin
	want string
}

func choiceCases() []choiceCase {
	return slices.Concat(chosenCases(), keptCases())
}

func chosenCases() []choiceCase {
	first, second := name("first"), name("second")
	value := name("v")
	onRow := func(key string) syntax.Part {
		return set(index(name("row"), text(key)), number("1"))
	}
	return []choiceCase{
		{
			name: "python picks the object first",
			lang: language.Python,
			twin: pair(method(first, "append", value), method(second, "append", value)),
			want: "name the object once under a name new to the function, target = first if ok else second, and use target",
		},
		{
			name: "python picks the key",
			lang: language.Python,
			twin: pair(onRow("a"), onRow("b")),
			want: `write the statement once with "a" if ok else "b" as the key`,
		},
		{
			name: "python picks the value",
			lang: language.Python,
			twin: pair(set(name("total"), name("None")), set(name("total"), name("size"))),
			want: "write the assignment once with None if ok else size",
		},
		{
			name: "typescript picks the object",
			lang: language.TypeScript,
			twin: pair(method(name("a"), "push", value), method(name("b"), "push", value)),
			want: "name the object once under a name new to the function, target = ok ? a : b, and use target",
		},
		{
			name: "typescript picks the assigned value",
			lang: language.TypeScript,
			twin: pair(set(name("label"), text("a")), set(name("label"), text("b"))),
			want: `write the assignment once with ok ? "a" : "b"`,
		},
		{
			name: "dart picks the argument",
			lang: language.Dart,
			twin: pair(
				method(name("sink"), "write", text("a")),
				method(name("sink"), "write", text("b")),
			),
			want: `write the call once with ok ? "a" : "b" as the argument`,
		},
		{
			name: "two booleans need no conditional",
			lang: language.JavaScript,
			twin: pair(set(name("on"), name("true")), set(name("on"), name("false"))),
			want: "assign the condition itself, as a boolean",
		},
	}
}

func keptCases() []choiceCase {
	value := name("v")
	return []choiceCase{
		{
			name: "a spread argument does not go into a conditional",
			lang: language.Python,
			twin: pair(call(name("run"), fixed("*a")), call(name("run"), fixed("*b"))),
		},
		{
			name: "a side that is already conditional stays",
			lang: language.TypeScript,
			twin: pair(set(name("v"), ternary("a ? b : c")), set(name("v"), number("1"))),
		},
		{
			name: "a side written over two lines stays",
			lang: language.JavaScript,
			twin: pair(call(name("run"), text("a\n b")), call(name("run"), text("a b"))),
		},
		{
			name: "a condition written over two lines stays",
			lang: language.JavaScript,
			twin: syntax.Twin{
				Condition: call(name("check"), fixed("() => {\n a()\n }")),
				Then:      []syntax.Part{set(name("x"), number("1"))},
				Else:      []syntax.Part{set(name("x"), number("2"))},
			},
		},
		{
			name: "a side with an assignment stays",
			lang: language.JavaScript,
			twin: pair(
				set(member(name("out"), "a"), set(name("b"), number("1"))),
				set(member(name("out"), "a"), set(name("b"), number("2"))),
			),
		},
		{
			name: "a condition that assigns stays",
			lang: language.Python,
			twin: syntax.Twin{
				Condition: set(name("m"), call(name("get"))),
				Then:      []syntax.Part{set(name("x"), number("1"))},
				Else:      []syntax.Part{set(name("x"), number("2"))},
			},
		},
		{
			name: "a comma condition stays",
			lang: language.JavaScript,
			twin: syntax.Twin{
				Condition: operator(",", call(name("run")), name("ok")),
				Then:      []syntax.Part{set(name("x"), number("1"))},
				Else:      []syntax.Part{set(name("x"), number("2"))},
			},
		},
		{
			name: "python keeps the if that a type checker reads",
			lang: language.Python,
			twin: syntax.Twin{
				Condition: name("TYPE_CHECKING"),
				Then:      []syntax.Part{set(name("Base"), name("One"))},
				Else:      []syntax.Part{set(name("Base"), call(name("make")))},
			},
		},
		{
			name: "a target is not chosen outside go",
			lang: language.TypeScript,
			twin: pair(set(name("a"), value), set(name("b"), value)),
		},
		{
			name: "an object that is a call stays",
			lang: language.TypeScript,
			twin: pair(
				method(call(name("expect"), name("card")), "toBe", value),
				method(member(call(name("expect"), name("card")), "not"), "toBe", value),
			),
		},
		{
			name: "a line past eighty columns stays",
			lang: language.TypeScript,
			twin: pair(
				set(name("label"), text(strings.Repeat("a", 40))),
				set(name("label"), text(strings.Repeat("b", 40))),
			),
		},
		{
			name: "another long statement counts for the eighty columns",
			lang: language.Dart,
			twin: syntax.Twin{
				Condition: name("ok"),
				Then: []syntax.Part{
					call(name("log"), name(strings.Repeat("a", 70))),
					set(name("label"), text("on")),
				},
				Else: []syntax.Part{
					call(name("log"), name(strings.Repeat("a", 70))),
					set(name("label"), text("off")),
				},
			},
		},
	}
}

func TestSide_choiceForm(t *testing.T) {
	t.Parallel()

	for _, testCase := range choiceCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := Advise(testCase.lang, testCase.twin)
			if got.Suggestion != testCase.want || ok != (testCase.want != "") {
				t.Errorf("Advise = %q, %v, want %q", got.Suggestion, ok, testCase.want)
			}
		})
	}
}
