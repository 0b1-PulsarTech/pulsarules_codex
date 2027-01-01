package mirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestSide_movesTest(t *testing.T) {
	t.Parallel()

	stored := member(member(name("box"), "cur"), "total")
	advance := call(member(name("box"), "advance"))
	testCases := []struct {
		name        string
		lang        language.ID
		condition   syntax.Part
		then, other syntax.Part
		want        bool
	}{
		{
			name: "a getter on the target path runs before a plain name", lang: language.JavaScript,
			condition: name("ok"),
			then:      set(stored, number("1")), other: set(stored, number("2")),
			want: true,
		},
		{
			name: "a call decides after a stored target", lang: language.JavaScript,
			condition: advance,
			then:      set(stored, number("1")), other: set(stored, number("2")),
			want: true,
		},
		{
			name: "python reads the value before the target", lang: language.Python,
			condition: advance,
			then:      set(stored, number("1")), other: set(stored, number("2")),
		},
		{
			name: "an earlier argument runs code", lang: language.Dart, condition: name("ok"),
			then:  call(name("put"), call(name("next")), number("1")),
			other: call(name("put"), call(name("next")), number("2")),
			want:  true,
		},
		{
			name: "a later argument runs code", lang: language.Dart, condition: name("ok"),
			then:  call(name("put"), number("1"), call(name("next"))),
			other: call(name("put"), number("2"), call(name("next"))),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			twin := pair(testCase.then, testCase.other)
			twin.Condition = testCase.condition
			spot, _ := pointOf(twin.Then, twin.Else)
			if got := (side{Twin: twin, point: spot}).movesTest(
				testCase.lang,
			); got != testCase.want {
				t.Errorf("movesTest = %v, want %v", got, testCase.want)
			}
		})
	}
}

func opaque(value string) syntax.Part { return syntax.Part{Kind: syntax.PartOther, Text: value} }

func many(condition syntax.Part, then, other []syntax.Part) syntax.Twin {
	return syntax.Twin{Condition: condition, Then: then, Else: other}
}

func orderCases() []choiceCase {
	first, second := name("first"), name("second")
	next := call(name("next"))
	one, two := number("1"), number("2")
	const before = "name the value first under a name new to the function, value = ok ? 1 : 2, and write the statements once"
	return []choiceCase{
		{
			name: "python runs the value before it finds the object", lang: language.Python,
			twin: pair(set(member(first, "size"), next), set(member(second, "size"), next)),
		},
		{
			name: "python runs the value before the key",
			lang: language.Python,
			twin: pair(set(index(name("row"), one), next), set(index(name("row"), two), next)),
			want: "name the value first under a name new to the function, value = 1 if ok else 2, and write the statements once",
		},
		{
			name: "a call between two uses may change the condition", lang: language.JavaScript,
			twin: pair(call(name("put"), one, next, one), call(name("put"), two, next, two)),
			want: before,
		},
		{
			name: "a call between two uses may replace the object", lang: language.JavaScript,
			twin: pair(
				call(name("put"), member(first, "size"), next, member(first, "size")),
				call(name("put"), member(second, "size"), next, member(second, "size")),
			),
		},
		{
			name: "the first of two statements may replace the object", lang: language.Dart,
			twin: many(
				name("ok"), []syntax.Part{method(first, "stop"), method(first, "log")},
				[]syntax.Part{method(second, "stop"), method(second, "log")},
			),
		},
		{
			name: "a list kept as text may hold a getter",
			lang: language.TypeScript,
			twin: pair(
				call(name("put"), opaque("[box.next]"), one),
				call(name("put"), opaque("[box.next]"), two),
			),
			want: before,
		},
		{
			name: "a negative number runs nothing", lang: language.Python,
			twin: pair(call(name("put"), opaque("-1"), one), call(name("put"), opaque("-1"), two)),
			want: "write the call once with 1 if ok else 2 as the argument",
		},
	}
}

func precedenceCases() []choiceCase {
	one, two := number("1"), number("2")
	flag := name("seen")
	merge := func(value string) syntax.Part {
		return syntax.Part{
			Kind: syntax.PartAssign, Name: "|=", Text: "seen |= " + value,
			Parts: []syntax.Part{flag, literal("", value)},
		}
	}
	comma := operator(",", call(name("log")), one)
	return []choiceCase{
		{
			name: "a conditional as the condition",
			lang: language.JavaScript,
			twin: many(
				ternary("a ? b : c"),
				[]syntax.Part{call(name("put"), one)},
				[]syntax.Part{call(name("put"), two)},
			),
		},
		{
			name: "a yield as the condition",
			lang: language.Python,
			twin: many(
				fixed("yield x"),
				[]syntax.Part{set(flag, one)},
				[]syntax.Part{set(flag, two)},
			),
		},
		{
			name: "a comma value", lang: language.JavaScript,
			twin: pair(set(flag, comma), set(flag, two)),
		},
		{
			name: "a literal beside an operator",
			lang: language.JavaScript,
			twin: pair(
				call(name("put"), operator("+", flag, one)),
				call(name("put"), operator("+", flag, two)),
			),
			want: "name the value first under a name new to the function, value = ok ? 1 : 2, and write the statements once",
		},
		{
			name: "a name beside an operator",
			lang: language.JavaScript,
			twin: pair(
				call(name("put"), operator("+", flag, name("a"))),
				call(name("put"), operator("+", flag, name("b"))),
			),
		},
		{
			name: "a boolean merged into another", lang: language.Python,
			twin: pair(merge("True"), merge("False")),
			want: "write the assignment once with True if ok else False",
		},
		{
			name: "the statement already has a value",
			lang: language.Python,
			twin: many(
				operator("&", name("value"), one), []syntax.Part{method(name("list"), "add", one)},
				[]syntax.Part{method(name("list"), "add", two)},
			),
			want: "name the value first under a name new to the function, choice = 1 if value & 1 else 2, and write the statements once",
		},
		{
			name: "a dart int may be written to a double",
			lang: language.Dart,
			twin: many(
				call(name("next")),
				[]syntax.Part{call(name("put"), one)},
				[]syntax.Part{call(name("put"), two)},
			),
			want: "name the value first, with the type it is written to, " +
				"under a name new to the function, value = next() ? 1 : 2, and write the statements once",
		},
	}
}

func TestAdvise_Order(t *testing.T) {
	t.Parallel()

	for _, testCase := range append(orderCases(), precedenceCases()...) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got, _ := Advise(testCase.lang, testCase.twin); got.Suggestion != testCase.want {
				t.Errorf("Advise suggestion = %q, want %q", got.Suggestion, testCase.want)
			}
		})
	}
}

func TestSide_goChannel(t *testing.T) {
	t.Parallel()

	first, second := member(name("box"), "first"), member(name("box"), "second")
	reset := call(name("reset"))
	testCases := []struct {
		name string
		twin syntax.Twin
	}{
		{"the value may replace the channel", pair(send(first, reset), send(second, reset))},
		{
			"an earlier statement may replace the channel",
			many(
				name("ok"),
				[]syntax.Part{reset, send(first, number("1"))},
				[]syntax.Part{reset, send(second, number("1"))},
			),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got, _ := Advise(language.Go, testCase.twin); got.Suggestion != "" {
				t.Errorf("Advise suggestion = %q, want none", got.Suggestion)
			}
			testCase.twin.Leave = syntax.ExitLoop
			if got, _ := Advise(language.Go, testCase.twin); got.Suggestion != exitContinue {
				t.Errorf("Advise suggestion = %q, want %q", got.Suggestion, exitContinue)
			}
		})
	}
}

func TestSide_movesObject(t *testing.T) {
	t.Parallel()

	const first = "name the value first under a name new to the function, value = "
	unary := func(op string) syntax.Part {
		return syntax.Part{
			Kind: syntax.PartWrap, Name: op, Text: op + " weird",
			Parts: []syntax.Part{name("weird")},
		}
	}
	testCases := []struct {
		name    string
		lang    language.ID
		earlier syntax.Part
		want    string
	}{
		{"a unary plus converts", language.JavaScript, unary("+"), "ok ? 1 : 2"},
		{"a python not calls the object", language.Python, unary("not"), "1 if ok else 2"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			twin := pair(
				call(name("put"), testCase.earlier, number("1")),
				call(name("put"), testCase.earlier, number("2")),
			)
			want := first + testCase.want + ", and write the statements once"
			if got, _ := Advise(testCase.lang, twin); got.Suggestion != want {
				t.Errorf("Advise suggestion = %q, want %q", got.Suggestion, want)
			}
		})
	}
}

func TestSide_goChannel_LocalBesideField(t *testing.T) {
	t.Parallel()

	field, local := member(name("box"), "ch"), name("spare")
	size := call(name("size"))
	twin := pair(send(field, size), send(local, size))
	twin.Types = map[string]string{"spare": "chan int"}
	if got, _ := Advise(language.Go, twin); got.Suggestion != "" {
		t.Errorf("Advise suggestion = %q, want none", got.Suggestion)
	}
}
