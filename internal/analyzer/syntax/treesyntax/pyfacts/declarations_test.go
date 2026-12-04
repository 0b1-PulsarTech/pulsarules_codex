package pyfacts

import (
	"slices"
	"testing"
)

func TestCollect_Declarations(t *testing.T) {
	t.Parallel()

	file := collect(t, "_LIMIT = 3", "count = 0", "def run():", "    return _LIMIT")
	names := make([]string, 0, len(file.Declarations))
	for _, decl := range file.Declarations {
		names = append(names, decl.Name)
	}
	if want := []string{"_LIMIT", "count"}; !slices.Equal(names, want) {
		t.Fatalf("declarations = %q, want %q", names, want)
	}
	if got := file.Declarations[0].Owners; !slices.Equal(got, []string{"run"}) {
		t.Fatalf("owners = %q, want [run]", got)
	}
}
