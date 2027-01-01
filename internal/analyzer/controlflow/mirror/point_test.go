package mirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type pointCase struct {
	name        string
	then, other syntax.Part
	role        Role
	first, last string
}

func pointCases() []pointCase {
	awaited := func(inner syntax.Part) syntax.Part {
		return syntax.Part{
			Kind: syntax.PartWrap, Name: "await", Text: "await " + inner.Text,
			Parts: []syntax.Part{inner},
		}
	}
	return []pointCase{
		{
			name: "the assigned value",
			then: set(name("a"), number("1")), other: set(name("a"), number("2")),
			role: RoleValue, first: "1", last: "2",
		},
		{
			name: "the target",
			then: set(name("a"), name("v")), other: set(name("b"), name("v")),
			role: RoleTarget, first: "a", last: "b",
		},
		{
			name: "two fields of one owner",
			then: step(member(name("x"), "a")), other: step(member(name("x"), "b")),
			role: RoleTarget, first: "x.a", last: "x.b",
		},
		{
			name:  "the owner of a field",
			then:  set(member(name("x"), "n"), number("1")),
			other: set(member(name("y"), "n"), number("1")),
			role:  RoleObject, first: "x", last: "y",
		},
		{
			name:  "the container",
			then:  step(index(name("m"), text("a"))),
			other: step(index(name("n"), text("a"))),
			role:  RoleContainer, first: "m", last: "n",
		},
		{
			name:  "the key",
			then:  step(index(name("m"), text("a"))),
			other: step(index(name("m"), text("b"))),
			role:  RoleKey, first: `"a"`, last: `"b"`,
		},
		{
			name: "an argument",
			then: call(name("f"), name("a")), other: call(name("f"), name("b")),
			role: RoleArgument, first: "a", last: "b",
		},
		{
			name: "the function",
			then: call(name("f"), name("a")), other: call(name("g"), name("a")),
			role: RoleFunction, first: "f", last: "g",
		},
		{
			name:  "an argument of an awaited call",
			then:  awaited(call(name("f"), name("a"))),
			other: awaited(call(name("f"), name("b"))),
			role:  RoleArgument, first: "a", last: "b",
		},
		{
			name:  "the slice of an append, repeated as its target",
			then:  appendTo(name("a"), name("v")),
			other: appendTo(name("b"), name("v")),
			role:  RoleTarget, first: "a", last: "b",
		},
		{
			name:  "an appended item",
			then:  appendTo(name("a"), text("x")),
			other: appendTo(name("a"), text("y")),
			role:  RoleArgument, first: `"x"`, last: `"y"`,
		},
		{
			name: "a sent value",
			then: send(name("ch"), number("1")), other: send(name("ch"), number("2")),
			role: RoleArgument, first: "1", last: "2",
		},
		{
			name: "a channel",
			then: send(name("a"), number("1")), other: send(name("b"), number("1")),
			role: RoleChannel, first: "a", last: "b",
		},
		{
			name: "the same difference twice counts once",
			then: call(
				name("f"),
				name("a"),
				name("a"),
			),
			other: call(name("f"), name("b"), name("b")),
			role:  RoleArgument,
			first: "a",
			last:  "b",
		},
		{
			name: "two differences have no point",
			then: call(
				name("f"),
				name("a"),
				name("b"),
			),
			other: call(name("f"), name("c"), name("d")),
		},
		{
			name: "another kind of statement has no point",
			then: step(name("a")), other: call(name("a")),
		},
	}
}

func TestPointOf(t *testing.T) {
	t.Parallel()

	for _, testCase := range pointCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			spot, _ := pointOf([]syntax.Part{testCase.then}, []syntax.Part{testCase.other})
			got := [3]string{string(spot.role), spot.then.Text, spot.other.Text}
			want := [3]string{string(testCase.role), testCase.first, testCase.last}
			if got != want {
				t.Errorf("pointOf = %q, want %q", got, want)
			}
		})
	}
}
