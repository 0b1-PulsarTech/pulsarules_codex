package pyfacts

import (
	"slices"
	"testing"
)

func TestCollect_DeclarationCtor(t *testing.T) {
	t.Parallel()

	file := collect(
		t,
		"ErrGone = ValueError('gone')",
		"ErrWrapped = errs.NotFoundError('x')",
		"ErrText = 'plain'",
		"ErrList = [1]",
	)
	got := make([]string, 0, len(file.Declarations))
	for _, decl := range file.Declarations {
		got = append(got, decl.Name+"="+decl.Ctor)
	}
	want := []string{"ErrGone=ValueError", "ErrWrapped=NotFoundError", "ErrText=", "ErrList="}
	if !slices.Equal(got, want) {
		t.Fatalf("ctors %q, want %q", got, want)
	}
}
