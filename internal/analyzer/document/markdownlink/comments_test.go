package markdownlink

import "testing"

func TestWithoutComments(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		src  string
		want string
	}{
		{"none", "a\nb\n", "a\nb\n"},
		{"in a line", "a <!-- [x](y.md) --> b\n", "a  b\n"},
		{"over several lines", "a <!-- x\ny\n--> b\nc\n", "a \n\n b\nc\n"},
		{"two of them", "<!---->a<!-- b -->c\n", "ac\n"},
		{"in code", "`<!--` a `-->`\n", "`<!--` a `-->`\n"},
		{"never closed", "a <!-- b\nc\n", "a <!-- b\nc\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := withoutComments(testCase.src); got != testCase.want {
				t.Errorf("withoutComments() = %q, want %q", got, testCase.want)
			}
		})
	}
}
