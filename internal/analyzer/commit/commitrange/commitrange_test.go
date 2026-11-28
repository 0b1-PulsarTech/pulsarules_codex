package commitrange

import "testing"

func TestResolve(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		history      string
		wantRange    string
		wantExplicit bool
	}{
		{"unset falls back to the upstream range", "", Default, false},
		{"given range is explicit", "main..HEAD", "main..HEAD", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rng, isExplicit := Resolve(testCase.history)
			if rng != testCase.wantRange || isExplicit != testCase.wantExplicit {
				t.Fatalf("Resolve = %q, %v", rng, isExplicit)
			}
		})
	}
}
