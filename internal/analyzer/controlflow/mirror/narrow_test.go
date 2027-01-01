package mirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func unary(op string, operand syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartWrap, Name: op, Text: op + " " + operand.Text,
		Parts: []syntax.Part{operand},
	}
}

func TestSide_hidesNarrowing(t *testing.T) {
	t.Parallel()

	value, row := name("v"), name("row")
	pushes := func(condition, item syntax.Part) syntax.Twin {
		return syntax.Twin{
			Condition: condition,
			Then:      []syntax.Part{method(name("as"), "push", item)},
			Else:      []syntax.Part{method(name("bs"), "push", item)},
		}
	}
	kind := member(row, "kind")
	testCases := []struct {
		name string
		lang language.ID
		twin syntax.Twin
		want bool
	}{
		{
			name: "a discriminant narrows its owner",
			lang: language.TypeScript,
			twin: pushes(operator("===", kind, text("a")), row),
		},
		{
			name: "plain javascript has no type to lose",
			lang: language.JavaScript,
			twin: pushes(operator("===", kind, text("a")), row),
			want: true,
		},
		{
			name: "a guard function narrows its argument",
			lang: language.TypeScript,
			twin: pushes(method(name("Array"), "isArray", value), value),
		},
		{
			name: "has narrows nothing",
			lang: language.TypeScript,
			twin: pushes(method(name("seen"), "has", value), value),
			want: true,
		},
		{
			name: "a type test narrows its value",
			lang: language.Dart,
			twin: pushes(operator("is", value, name("A")), value),
		},
		{
			name: "a null test narrows its value",
			lang: language.Dart,
			twin: pushes(operator("!=", value, literal("null", "null")), value),
		},
		{
			name: "two names compared with each other narrow nothing",
			lang: language.TypeScript,
			twin: pushes(operator("===", value, name("other")), value),
			want: true,
		},
		{
			name: "a negated typeof narrows its value",
			lang: language.Svelte,
			twin: pushes(
				unary("!", operator("===", unary("typeof", value), text("string"))), value,
			),
		},
		{
			name: "a truthy name narrows it in typescript",
			lang: language.TypeScript,
			twin: pushes(member(value, "ready"), value),
		},
		{
			name: "a boolean name narrows nothing in dart",
			lang: language.Dart,
			twin: pushes(name("v"), value),
			want: true,
		},
		{
			name: "a narrowed name the line does not use is no harm",
			lang: language.TypeScript,
			twin: pushes(operator("instanceof", name("other"), name("A")), value),
			want: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if _, got := Advise(testCase.lang, testCase.twin); got != testCase.want {
				t.Errorf("Advise = %v, want %v", got, testCase.want)
			}
		})
	}
}
