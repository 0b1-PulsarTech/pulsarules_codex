package profile

import "testing"

func TestParse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		input  string
		want   Name
		wantOK bool
	}{
		{"unset is the full profile", "", Full, true},
		{"coordinator", "coordinator", Coordinator, true},
		{"an unknown name falls back to full", "reviewer", Full, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, ok := Parse(testCase.input)
			if got != testCase.want || ok != testCase.wantOK {
				t.Fatalf("Parse(%q) = %q %v, want %q %v",
					testCase.input, got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
