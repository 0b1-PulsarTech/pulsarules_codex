package memorybudget

import (
	"errors"
	"testing"

	"golang.org/x/sys/unix"
)

func TestAvailable_Darwin(t *testing.T) {
	t.Parallel()

	total, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		t.Fatalf("hw.memsize: %v", err)
	}
	got, err := Available()
	if err != nil || got == 0 || got > total {
		t.Fatalf("Available() = %d, %v; want a positive share of %d", got, err, total)
	}
}

func TestFreeShare(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		level   uint32
		want    uint64
		wantErr error
	}{
		{name: "a share of the total", level: 81, want: 810},
		{name: "all of it", level: 100, want: 1000},
		{name: "no reading", wantErr: errFreeLevel},
		{name: "above a percentage", level: 101, wantErr: errFreeLevel},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := freeShare(1000, testCase.level)
			if got != testCase.want || !errors.Is(err, testCase.wantErr) {
				t.Fatalf("freeShare() = %d, %v; want %d, %v",
					got, err, testCase.want, testCase.wantErr)
			}
		})
	}
}
