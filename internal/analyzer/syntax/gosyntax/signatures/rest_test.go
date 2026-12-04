package signatures

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Rest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   syntax.Rest
	}{
		{
			"no variadic",
			"package p\n\nfunc f(items []int) int { return items[0] }\n",
			syntax.Rest{},
		},
		{
			"unnamed variadic", "package p\n\nfunc f(...int) {}\n", syntax.Rest{},
		},
		{
			"reads by position",
			"package p\n\nfunc f(n int, opts ...int) int {\n\treturn opts[n] + opts[1]\n}\n",
			syntax.Rest{Name: "opts", Line: 3, Reads: []int{4, 4}},
		},
		{
			"shadowed in a nested block",
			"package p\n\nfunc f(opts ...int) int {\n\tif true {\n\t\topts := []int{1}\n" +
				"\t\treturn opts[0]\n\t}\n\treturn 0\n}\n",
			syntax.Rest{Name: "opts", Line: 3},
		},
		{
			"ranging is not a read by position",
			"package p\n\nfunc f(opts ...int) {\n\tfor range opts {\n\t}\n}\n",
			syntax.Rest{Name: "opts", Line: 3},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs, _ := collect(t, testCase.source)
			got := funcs[0].Rest
			if got.Name != testCase.want.Name || got.Line != testCase.want.Line ||
				!slices.Equal(got.Reads, testCase.want.Reads) {
				t.Fatalf("Rest = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestClosures_Rest(t *testing.T) {
	t.Parallel()

	source := "package p\n\nvar f = func(opts ...int) int {\n\treturn opts[0]\n}\n"
	closures := parseClosures(t, source)
	want := syntax.Rest{Name: "opts", Line: 3, Reads: []int{4}}
	got := closures[0].Rest
	if got.Name != want.Name || got.Line != want.Line || !slices.Equal(got.Reads, want.Reads) {
		t.Fatalf("Rest = %+v, want %+v", got, want)
	}
}
