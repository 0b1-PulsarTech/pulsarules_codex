package calls

import "testing"

func TestCollectInterpolated(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		arg  string
		want bool
	}{
		{name: "plain string", arg: "'order sent'"},
		{name: "template", arg: "`order ${id} sent`", want: true},
		{name: "template without a hole", arg: "`order sent`"},
		{name: "concatenation with a value", arg: "'order ' + id", want: true},
		{name: "concatenation with a constant", arg: "PREFIX + 'sent'"},
		{name: "sum of numbers", arg: "total + 1"},
		{name: "identifier", arg: "id"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, "probe("+testCase.arg+")").Calls[0].Args[0].Interpolated
			if got != testCase.want {
				t.Fatalf("interpolated = %v, want %v", got, testCase.want)
			}
		})
	}
}
