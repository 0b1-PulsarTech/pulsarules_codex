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
