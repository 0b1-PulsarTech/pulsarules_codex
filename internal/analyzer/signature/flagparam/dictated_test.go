package flagparam

import "testing"

func TestIsSetterName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		want bool
	}{
		{"SetEnabled", true},
		{"setEnabled", true},
		{"set_enabled", true},
		{"Settle", false},
		{"settle", false},
		{"set", false},
		{"Set", false},
		{"set_", false},
		{"reset", false},
		{"enable", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isSetterName(testCase.name); got != testCase.want {
				t.Fatalf("isSetterName(%q) = %v, want %v", testCase.name, got, testCase.want)
			}
		})
	}
}
