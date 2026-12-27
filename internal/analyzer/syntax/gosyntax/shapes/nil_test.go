package shapes

import (
	"go/parser"
	"testing"
)

func TestIsNil(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, source string
		want         bool
	}{
		{"nil", "nil", true},
		{"other name", "value", false},
		{"call", "load()", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			expr, err := parser.ParseExpr(testCase.source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := IsNil(expr); got != testCase.want {
				t.Fatalf("got %t, want %t", got, testCase.want)
			}
		})
	}
}
