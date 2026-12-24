package gate

import (
	"slices"
	"testing"
)

func TestJoinGoFlags(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name  string
		base  string
		added string
		want  string
	}{
		{
			name: "both sides are kept",
			base: "-trimpath", added: "-tags=a",
			want: "-trimpath -tags=a",
		},
		{
			name: "a flag named by both comes from the added side",
			base: "-tags=old --mod=mod -race", added: "-tags=new -mod=vendor",
			want: "-race -tags=new -mod=vendor",
		},
		{name: "an empty base gives the added flags", added: "-tags=a", want: "-tags=a"},
		{name: "nothing added keeps the base", base: "-trimpath", want: "-trimpath"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := JoinGoFlags(testCase.base, testCase.added); got != testCase.want {
				t.Errorf("JoinGoFlags() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestMergeEnv(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		base []string
		over []string
		want []string
	}{
		{
			name: "a new name is added and a known one replaced",
			base: []string{"A=1", "B=2"}, over: []string{"B=3", "C=4"},
			want: []string{"A=1", "B=3", "C=4"},
		},
		{
			name: "goflags are joined, not replaced",
			base: []string{"GOFLAGS=-tags=a -race"}, over: []string{"GOFLAGS=-tags=b"},
			want: []string{"GOFLAGS=-race -tags=b"},
		},
		{
			name: "nothing over keeps the base",
			base: []string{"A=1", "A=2"}, want: []string{"A=1", "A=2"},
		},
		{name: "an empty base takes the over side", over: []string{"A=1"}, want: []string{"A=1"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := slices.Clone(testCase.base)
			got := mergeEnv(base, testCase.over)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("mergeEnv() = %q, want %q", got, testCase.want)
			}
			if !slices.Equal(base, testCase.base) {
				t.Errorf("mergeEnv() changed its input to %q", base)
			}
		})
	}
}
