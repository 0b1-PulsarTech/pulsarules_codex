package dialect

import "testing"

func TestOutput_SubagentStop(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		dialect string
		denials []string
		want    string
	}{
		{
			name: "a denial blocks the subagent", denials: []string{"fix it"},
			want: `{"decision":"block","reason":"fix it"}` + "\n",
		},
		{
			name: "denials join", denials: []string{"a", "b"},
			want: `{"decision":"block","reason":"a\n\nb"}` + "\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			out := NewOutput(testCase.dialect)
			for _, reason := range testCase.denials {
				out.Deny("SubagentStop", reason)
			}
			got, err := out.Take()
			if err != nil || string(got) != testCase.want {
				t.Errorf("Take() = %q, %v, want %q", got, err, testCase.want)
			}
		})
	}
}
