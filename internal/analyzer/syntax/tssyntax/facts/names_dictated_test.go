package facts

import (
	"slices"
	"testing"
)

func TestNameDictated(t *testing.T) {
	t.Parallel()

	file := collectOf(
		t,
		"function f(r: R) { const { chatId, voter } = r; use(chatId, voter); }",
		Options{},
	)
	type wantRow struct {
		name     string
		dictated bool
	}
	got := make([]wantRow, 0, len(file.Names))
	for _, name := range file.Names {
		got = append(got, wantRow{name.Name, name.Dictated})
	}
	want := []wantRow{{"f", false}, {"r", false}, {"chatId", true}, {"voter", true}}
	if !slices.Equal(got, want) {
		t.Fatalf("dictated\n got %+v\nwant %+v", got, want)
	}
}
