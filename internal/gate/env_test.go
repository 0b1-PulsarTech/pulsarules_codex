package gate

import "testing"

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
