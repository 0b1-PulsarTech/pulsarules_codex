package holdstate

import (
	"reflect"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestState_Fill(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		fill   func(state *State)
		want   syntax.Hold
		isKept bool
	}{
		{name: "nothing recorded", fill: func(*State) {}, want: syntax.Hold{Line: 3}, isKept: true},
		{
			name: "uses and arguments are listed once in order",
			fill: func(state *State) {
				state.Use("Read")
				state.Use("Close")
				state.Use("Read")
				state.Give("io.Copy")
				state.Give("io.Copy")
			},
			want: syntax.Hold{
				Line: 3, Uses: []string{"Read", "Close"}, Given: []string{"io.Copy"},
			},
			isKept: true,
		},
		{
			name: "an argument of a callee with no name",
			fill: func(state *State) { state.Give("") },
			want: syntax.Hold{Line: 3},
		},
		{name: "dropped", fill: (*State).Drop, want: syntax.Hold{Line: 3}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			states := map[int]*State{}
			testCase.fill(Of(states, 1))
			got, isKept := Of(states, 1).Fill(syntax.Hold{Line: 3})
			if !reflect.DeepEqual(got, testCase.want) || isKept != testCase.isKept {
				t.Fatalf(
					"Fill() = %+v, %v, want %+v, %v",
					got,
					isKept,
					testCase.want,
					testCase.isKept,
				)
			}
		})
	}
}
