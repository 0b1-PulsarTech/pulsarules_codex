package command

import (
	"slices"
	"testing"
)

func TestDecodeOutput(t *testing.T) {
	t.Parallel()

	got, err := DecodeOutput("tsc-text", []byte("a.ts(2,3): error TS2322: bad type.\n"))
	want := []Diagnostic{{Code: "ts2322", File: "a.ts", Line: 2, Message: "bad type."}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %+v, %v, want %+v", got, err, want)
	}
	if _, err = DecodeOutput("nope", nil); err == nil {
		t.Error("unknown format: want an error")
	}
	if exits := ReportingExits("ruff-check-json"); !slices.Equal(exits, []int{1}) {
		t.Errorf("ruff exits = %v, want [1]", exits)
	}
}
