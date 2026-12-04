package editintent

import "testing"

func TestApply(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		before      string
		old         string
		isAll       bool
		want        string
		wantApplied bool
	}{
		{name: "single", before: "a b c", old: "b", want: "a x c", wantApplied: true},
		{name: "ambiguous", before: "b b", old: "b", want: "b b"},
		{
			name: "ambiguous all", before: "b b", old: "b", isAll: true,
			want: "x x", wantApplied: true,
		},
		{name: "missing", before: "a", old: "z", want: "a"},
		{name: "missing all", before: "a", old: "z", isAll: true, want: "a"},
		{name: "empty old", before: "a", old: "", want: "a"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			apply := Apply
			if testCase.isAll {
				apply = ApplyAll
			}
			got, applied := apply(testCase.before, testCase.old, "x")
			if got != testCase.want || applied != testCase.wantApplied {
				t.Fatalf("got %q %v", got, applied)
			}
		})
	}
}
