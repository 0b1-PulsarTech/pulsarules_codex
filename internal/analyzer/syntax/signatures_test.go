package syntax

import "testing"

func TestOneLine(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, text, want string
	}{
		{name: "several lines are joined by one space", text: "a\n\t\tb", want: "a b"},
		{name: "empty lines are dropped", text: "f(a,\n\n\tb,\n)\n", want: "f(a, b, )"},
		{name: "space inside a line stays", text: "\"a  b\"", want: "\"a  b\""},
		{
			name: "a string over two lines stays",
			text: "f(`a\n  b`,\n\tc)",
			want: "f(`a\n  b`,\n\tc)",
		},
		{
			name: "a triple quoted string stays",
			text: "f(\"\"\"a\n b\"\"\")",
			want: "f(\"\"\"a\n b\"\"\")",
		},
		{name: "a continued line stays", text: "a + \\\n b", want: "a + \\\n b"},
		{name: "a slash comment stays on its line", text: "f(1, // a\n 2)", want: "f(1, // a\n 2)"},
		{name: "a hash comment stays on its line", text: "f(1, # a\n 2)", want: "f(1, # a\n 2)"},
		{name: "marks on a single line change nothing", text: "f(`a`) // b\n", want: "f(`a`) // b"},
		{
			name: "a body over two lines stays",
			text: "func() {\n a()\n b()\n}",
			want: "func() {\n a()\n b()\n}",
		},
		{name: "a CR LF continued line stays", text: "a + \\\r\n b", want: "a + \\\r\n b"},
		{name: "empty text", text: "", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := OneLine(testCase.text); got != testCase.want {
				t.Errorf("OneLine = %q, want %q", got, testCase.want)
			}
		})
	}
}
