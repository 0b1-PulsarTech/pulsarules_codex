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
		{name: "lazy placeholder", arg: "'order %s sent', order_id"},
		{name: "format string", arg: "f'order {order_id} sent'", want: true},
		{name: "format string without a hole", arg: "f'order sent'"},
		{name: "percent operator", arg: "'order %s sent' % order_id", want: true},
		{name: "format method", arg: "'order {} sent'.format(order_id)", want: true},
		{name: "concatenation with a value", arg: "'order ' + order_id", want: true},
		{name: "concatenation with a constant", arg: "PREFIX + 'sent'"},
		{name: "remainder of numbers", arg: "total % 2"},
		{name: "identifier", arg: "order_id"},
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
