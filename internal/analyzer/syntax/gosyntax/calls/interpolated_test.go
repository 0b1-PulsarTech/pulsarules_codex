package calls

import "testing"

func TestCollectInterpolated(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		arg  string
		want bool
	}{
		{name: "plain string", arg: `"order sent"`},
		{name: "format call", arg: `fmt.Sprintf("order %s sent", id)`, want: true},
		{name: "print join", arg: `fmt.Sprint("order ", id)`, want: true},
		{name: "concatenation with a value", arg: `"order " + id + " sent"`, want: true},
		{name: "concatenation with a constant", arg: `prefix + "sent"`},
		{name: "concatenation of literals", arg: `"order " + "sent"`},
		{name: "sum of numbers", arg: `total + 1`},
		{name: "another call", arg: `strings.ToUpper("sent")`},
		{name: "identifier", arg: `id`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body := "package p\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\nconst prefix = \"order \"\n\n" +
				"func run(id string, total int) { probe(" + testCase.arg + ") }\n"
			got := collect(t, body).Calls[0].Args[0].Interpolated
			if got != testCase.want {
				t.Fatalf("interpolated = %v, want %v", got, testCase.want)
			}
		})
	}
}
