package memorybudget

import (
	"errors"
	"testing"
)

func TestParseBatch(t *testing.T) {
	t.Parallel()

	const ceiling = 4 << 20
	testCases := []struct {
		name      string
		override  string
		available uint64
		unknown   error
		want      uint64
	}{
		{name: "a large machine is held at the ceiling", available: 8 << 30, want: ceiling},
		{name: "a tight machine takes its share", available: 256 << 20, want: 1 << 20},
		{name: "unknown memory takes the ceiling", unknown: errors.ErrUnsupported, want: ceiling},
		{name: "the override wins", override: "123", available: 8 << 30, want: 123},
		{name: "a bad override is ignored", override: "4MiB", available: 8 << 30, want: ceiling},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := parseBatch(testCase.override, testCase.available, testCase.unknown)
			if got != testCase.want {
				t.Fatalf("parseBatch() = %d, want %d", got, testCase.want)
			}
		})
	}
}
