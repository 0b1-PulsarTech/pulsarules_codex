package sqlscan

import "testing"

func TestDollarTag(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		rest string
		want string
	}{
		{rest: "$$ x", want: "$$"},
		{rest: "$body$ x", want: "$body$"},
		{rest: "$_a1$", want: "$_a1$"},
		{rest: "$1", want: ""},
		{rest: "$1$", want: ""},
		{rest: "$abc", want: ""},
		{rest: "$", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.rest, func(t *testing.T) {
			t.Parallel()
			if got := DollarTag(testCase.rest); got != testCase.want {
				t.Fatalf("DollarTag(%q) = %q, want %q", testCase.rest, got, testCase.want)
			}
		})
	}
}

func TestQuotedEnd(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		src   string
		pos   int
		quote byte
		want  int
	}{
		{"plain", "'ab' x", 0, '\'', 4},
		{"doubled quote", "'a''b' x", 0, '\'', 6},
		{"backslash is literal", `'a\' x`, 0, '\'', 4},
		{"escape string skips backslash quote", `E'a\'b' x`, 1, '\'', 7},
		{"lowercase escape prefix", `e'a\'b' x`, 1, '\'', 7},
		{"word before the quote is not a prefix", `xE'a\' x`, 2, '\'', 6},
		{"unterminated", "'abc", 0, '\'', 4},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := QuotedEnd(testCase.src, testCase.pos, testCase.quote); got != testCase.want {
				t.Fatalf(
					"QuotedEnd(%q, %d) = %d, want %d",
					testCase.src,
					testCase.pos,
					got,
					testCase.want,
				)
			}
		})
	}
}
