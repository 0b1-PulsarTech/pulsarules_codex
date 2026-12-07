package calls

import (
	"slices"
	"testing"
)

func TestCollectBoolArgs(t *testing.T) {
	t.Parallel()

	facts := collect(t, "package x\n\nfunc f() {\n\trun(true, false, on, 1, \"s\", !on)\n}\n")
	got := make([]bool, 0, len(facts.Calls[0].Args))
	for _, arg := range facts.Calls[0].Args {
		got = append(got, arg.Bool)
	}
	if want := []bool{true, true, false, false, false, false}; !slices.Equal(got, want) {
		t.Fatalf("Bool = %v, want %v", got, want)
	}
}
