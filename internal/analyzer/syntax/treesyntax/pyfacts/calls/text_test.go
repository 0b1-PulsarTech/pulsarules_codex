package calls

import "testing"

func TestCollectTextFacts(t *testing.T) {
	t.Parallel()

	type textFact struct {
		isText      bool
		lead, trail string
	}
	testCases := []struct {
		name        string
		arg         string
		want        bool
		lead, trail string
	}{
		{
			name: "plain string", arg: "'Invalid session.'",
			want: true, lead: "Invalid session.", trail: "Invalid session.",
		},
		{name: "raw string", arg: "r'raw'", want: true, lead: "raw", trail: "raw"},
		{
			name:  "format string without hole",
			arg:   "f'Hello'",
			want:  true,
			lead:  "Hello",
			trail: "Hello",
		},
		{
			name: "interpolation at start", arg: "f'{name} missing.'",
			want: true, lead: "", trail: " missing.",
		},
		{
			name: "interpolation in middle", arg: "f'at {name} failed.'",
			want: true, lead: "at ", trail: " failed.",
		},
		{name: "interpolation at end", arg: "f'at {name}'", want: true, lead: "at ", trail: ""},
		{
			name: "implicit concatenation", arg: "'Invalid ' 'session.'",
			want: true, lead: "Invalid session.", trail: "Invalid session.",
		},
		{
			name: "implicit concatenation around hole", arg: "'at ' f'{name}' ' failed.'",
			want: true, lead: "at ", trail: " failed.",
		},
		{
			name: "implicit concatenation after hole", arg: "f'{name}' ' missing.'",
			want: true, lead: "", trail: " missing.",
		},
		{name: "plus concatenation", arg: "'at ' + name"},
		{name: "identifier", arg: "name"},
		{name: "integer", arg: "2"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			calls := collect(t, "probe("+testCase.arg+")").Calls
			if len(calls) != 1 || len(calls[0].Args) != 1 {
				t.Fatalf("calls = %+v", calls)
			}
			arg := calls[0].Args[0]
			got := textFact{arg.IsText, arg.Lead, arg.Trail}
			want := textFact{testCase.want, testCase.lead, testCase.trail}
			if got != want {
				t.Fatalf("text = %+v, want %+v", got, want)
			}
		})
	}
}
