package quietstop

import "testing"

func TestYields(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		turn Turn
		want bool
	}{
		{name: "nothing to go by"},
		{name: "a reply that asks", turn: Turn{Reply: "which one?"}, want: true},
		{name: "a prompt that says stop", turn: Turn{Prompt: "pare"}, want: true},
		{name: "a prompt that says stop in english", turn: Turn{Prompt: "stop."}, want: true},
		{name: "a prompt that is a task", turn: Turn{Prompt: "stop the worker when it idles"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Yields(testCase.turn); got != testCase.want {
				t.Errorf("Yields() = %v, want %v", got, testCase.want)
			}
		})
	}
}
