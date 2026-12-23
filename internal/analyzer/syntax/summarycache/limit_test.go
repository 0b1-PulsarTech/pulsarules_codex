package summarycache

import "testing"

func TestParseLimit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		raw       string
		want      Limit
		wantKnown bool
	}{
		{"unset", "", LimitDefault, true},
		{"off, padded and upper case", " OFF\n", LimitOff, true},
		{"size in MiB", "64", 64 * mebibyte, true},
		{"zero", "0", LimitDefault, false},
		{"negative", "-1", LimitDefault, false},
		{"a word", "always", LimitDefault, false},
		{"overflows bytes", "9223372036854775807", LimitDefault, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, known := ParseLimit(testCase.raw)
			if got != testCase.want || known != testCase.wantKnown {
				t.Fatalf("ParseLimit(%q) = %d, %v; want %d, %v",
					testCase.raw, got, known, testCase.want, testCase.wantKnown)
			}
		})
	}
}
