package declarations

import (
	"slices"
	"testing"
)

func TestCollect_Ctor(t *testing.T) {
	t.Parallel()

	const source = `export const ErrGone = new Error("gone");
export const ErrWrapped = new errors.NotFoundError("x");
export const ErrCalled = makeError("y");
export const ErrText = "plain";
export const ErrList = [1];
`
	decls := collectOf(source, nil)
	got := make([]string, 0, len(decls))
	for _, decl := range decls {
		got = append(got, decl.Name+"="+decl.Ctor)
	}
	want := []string{
		"ErrGone=Error", "ErrWrapped=NotFoundError", "ErrCalled=makeError", "ErrText=",
		"ErrList=",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ctors %q, want %q", got, want)
	}
}
