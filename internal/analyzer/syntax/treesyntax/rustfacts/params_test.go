package rustfacts

import (
	"slices"
	"testing"
)

func TestCollect_Params(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []int
	}{
		{
			name:  "six parameters",
			lines: []string{"fn a(b: u8, c: u8, d: u8, e: u8, f: u8, g: u8) {}"},
			want:  []int{6},
		},
		{
			name: "self is the receiver",
			lines: []string{
				"impl S {",
				"    fn run(&self, b: u8, c: u8, d: u8, e: u8, f: u8) {}",
				"}",
			},
			want: []int{5},
		},
		{
			name: "a self with a type is the receiver too",
			lines: []string{
				"impl S {",
				"    fn a(self: Arc<Self>, b: u8) {}",
				"    fn c(mut self: Box<Self>) {}",
				"    fn d(self: Pin<&mut Self>, e: u8, f: u8) {}",
				"}",
			},
			want: []int{1, 0, 2},
		},
		{
			name:  "a pattern is one parameter and an attribute is none",
			lines: []string{"fn a((b, c): (u8, u8), #[allow(x)] mut d: u8) {}"},
			want:  []int{2},
		},
		{
			name:  "closure parameters with and without types",
			lines: []string{"fn a() { let b = |x: u8, y, (z, w)| x; }"},
			want:  []int{0, 3},
		},
		{
			name:  "an ignored closure parameter counts",
			lines: []string{"fn a() { let b = |_, c| c; }"},
			want:  []int{0, 2},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			functions := collect(t, testCase.lines...).Functions
			got := make([]int, 0, len(functions))
			for _, fn := range functions {
				got = append(got, fn.Params)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("params %v, want %v", got, testCase.want)
			}
		})
	}
}
