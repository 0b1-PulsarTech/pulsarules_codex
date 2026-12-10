package command

import (
	"errors"
	"fmt"
	"testing"
)

func TestExitCode(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		err  error
		want int
	}{
		{name: "findings exit 1", err: ErrFindings, want: 1},
		{name: "a plain failure exits 1", err: errors.New("boom"), want: 1},
		{name: "a usage error exits 2", err: fmt.Errorf("flag: %w", ErrUsage), want: 2},
		{
			name: "a gate that could not judge exits 2",
			err:  fmt.Errorf("gate: %w", ErrUnjudged),
			want: 2,
		},
		{
			name: "findings outrank an unjudged wrap",
			err:  errors.Join(ErrFindings, ErrUnjudged),
			want: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := ExitCode(testCase.err); got != testCase.want {
				t.Errorf("ExitCode(%v) = %d, want %d", testCase.err, got, testCase.want)
			}
		})
	}
}
