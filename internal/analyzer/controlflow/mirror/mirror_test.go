package mirror

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func name(text string) syntax.Part { return syntax.Part{Kind: syntax.PartName, Text: text} }

func literal(kind, text string) syntax.Part {
	return syntax.Part{Kind: syntax.PartLiteral, Name: kind, Text: text}
}

func text(value string) syntax.Part { return literal("string", `"`+value+`"`) }

func number(value string) syntax.Part { return literal("int", value) }

func member(owner syntax.Part, field string) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartMember, Name: field,
		Text: owner.Text + "." + field, Parts: []syntax.Part{owner},
	}
}

func index(container, key syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartIndex, Text: container.Text + "[" + key.Text + "]",
		Parts: []syntax.Part{container, key},
	}
}

func call(callee syntax.Part, arguments ...syntax.Part) syntax.Part {
	written := make([]string, 0, len(arguments))
	for _, argument := range arguments {
		written = append(written, argument.Text)
	}
	return syntax.Part{
		Kind: syntax.PartCall, Text: callee.Text + "(" + strings.Join(written, ", ") + ")",
		Parts: append([]syntax.Part{callee}, arguments...),
	}
}

func operator(op string, left, right syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartWrap, Name: op, Text: left.Text + " " + op + " " + right.Text,
		Parts: []syntax.Part{left, right},
	}
}

func set(target, value syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartAssign, Name: "=", Text: target.Text + " = " + value.Text,
		Parts: []syntax.Part{target, value},
	}
}

func appendTo(target syntax.Part, items ...syntax.Part) syntax.Part {
	return set(target, call(name("append"), append([]syntax.Part{target}, items...)...))
}

func step(target syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartStep, Name: "++", Text: target.Text + "++", Parts: []syntax.Part{target},
	}
}

func send(channel, value syntax.Part) syntax.Part {
	return syntax.Part{
		Kind: syntax.PartSend, Text: channel.Text + " <- " + value.Text,
		Parts: []syntax.Part{channel, value},
	}
}

func pair(then, other syntax.Part) syntax.Twin {
	return syntax.Twin{
		Condition: name("ok"),
		Then:      []syntax.Part{then},
		Else:      []syntax.Part{other},
	}
}

func TestAdvise(t *testing.T) {
	t.Parallel()

	const differs = "both sides of this if are the same statement and differ only in "
	long := strings.Repeat("a", 38)
	testCases := []struct {
		name   string
		twin   syntax.Twin
		want   Advice
		wantOK bool
	}{
		{
			name: "a literal of forty letters is still shown",
			twin: syntax.Twin{
				Condition: name("ok"),
				Then:      []syntax.Part{set(name("v"), text(long))},
				Else:      []syntax.Part{set(name("v"), text("b"))},
				Types:     map[string]string{"v": "string"},
			},
			want: Advice{
				Message:    differs + `"` + long + `" and "b"`,
				Suggestion: `set v = "b" before the if and keep only v = "` + long + `" inside it`,
			},
			wantOK: true,
		},
		{name: "different functions", twin: pair(call(name("one")), call(name("two")))},
		{
			name: "a different number of arguments",
			twin: pair(call(name("f"), number("1")), call(name("f"), number("1"), number("2"))),
		},
		{
			name: "two differences",
			twin: pair(set(name("a"), number("1")), set(name("b"), number("2"))),
		},
		{name: "no difference", twin: pair(call(name("f")), call(name("f")))},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := Advise(language.Go, testCase.twin)
			if got != testCase.want || ok != testCase.wantOK {
				t.Errorf("Advise = %+v, %v, want %+v, %v", got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}

func TestAdvise_LongText(t *testing.T) {
	t.Parallel()

	long := text(strings.Repeat("word ", 12))
	wrapped := call(member(name("fmt"), "Sprintf"), text("%s and then some more words %s"))
	testCases := []struct {
		name  string
		then  syntax.Part
		other syntax.Part
		want  Advice
	}{
		{
			name: "a long literal is described and not cut", then: long, other: text("y"),
			want: Advice{
				Message: "both sides of this if are the same statement and differ only in " +
					`the long literal of the if side and "y"`,
				Suggestion: `set out = "y" before the if and keep only out = ` +
					"the long literal of the if side inside it",
			},
		},
		{
			name: "a literal over two lines is described", then: text("a\n b"), other: text("y"),
			want: Advice{
				Message: "both sides of this if are the same statement and differ only in " +
					`the long literal of the if side and "y"`,
				Suggestion: `set out = "y" before the if and keep only out = ` +
					"the long literal of the if side inside it",
			},
		},
		{
			name: "a long call holding quotes is described", then: wrapped, other: text("x"),
			want: Advice{
				Message: "both sides of this if are the same statement and differ only in " +
					`the long expression of the if side and "x"`,
				Suggestion: `set out = "x" before the if and keep only out = ` +
					"the long expression of the if side inside it",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			twin := pair(set(name("out"), testCase.then), set(name("out"), testCase.other))
			twin.Types, twin.Leave = map[string]string{"out": "string"}, syntax.ExitReturn
			if got, _ := Advise(language.Go, twin); got != testCase.want {
				t.Errorf("Advise = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
