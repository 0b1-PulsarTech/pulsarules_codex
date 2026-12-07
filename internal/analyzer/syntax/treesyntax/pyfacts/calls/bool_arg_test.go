package calls

import (
	"slices"
	"testing"
)

func TestCollectBoolArgs(t *testing.T) {
	t.Parallel()

	facts := collect(t, "run(True, False, on, 1, 'x', not on, flag=True)")
	got := make([]bool, 0, len(facts.Calls[0].Args))
	for _, arg := range facts.Calls[0].Args {
		got = append(got, arg.Bool)
	}
	if want := []bool{true, true, false, false, false, false, true}; !slices.Equal(got, want) {
		t.Fatalf("Bool = %v, want %v", got, want)
	}
}
