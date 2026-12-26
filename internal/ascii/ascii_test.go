package ascii

import "testing"

func TestIsDigit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		char byte
		want bool
	}{
		{"zero", '0', true},
		{"nine", '9', true},
		{"before zero", '/', false},
		{"after nine", ':', false},
		{"letter", 'a', false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsDigit(testCase.char); got != testCase.want {
				t.Fatalf("IsDigit(%q) = %v, want %v", testCase.char, got, testCase.want)
			}
		})
	}
}

func TestIsIdentStart(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		char byte
		want bool
	}{
		{"underscore", '_', true},
		{"dollar", '$', true},
		{"lower letter", 'a', true},
		{"upper letter", 'Z', true},
		{"digit", '0', false},
		{"dot", '.', false},
		{"multibyte byte", 0xc3, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsIdentStart(testCase.char); got != testCase.want {
				t.Fatalf(
					"IsIdentStart(%q) = %v, want %v",
					testCase.char, got, testCase.want,
				)
			}
		})
	}
}

func TestIsLetter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		char byte
		want bool
	}{
		{"lower start", 'a', true},
		{"lower end", 'z', true},
		{"upper start", 'A', true},
		{"upper end", 'Z', true},
		{"before upper", '@', false},
		{"between cases", '[', false},
		{"before lower", '`', false},
		{"after lower", '{', false},
		{"digit", '0', false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsLetter(testCase.char); got != testCase.want {
				t.Fatalf("IsLetter(%q) = %v, want %v", testCase.char, got, testCase.want)
			}
		})
	}
}
