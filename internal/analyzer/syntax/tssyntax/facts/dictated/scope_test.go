package dictated

import (
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

func TestIsWrapper(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		kind ast.Kind
		want bool
	}{
		{"parenthesized", ast.KindParenthesizedExpression, true},
		{"as expression", ast.KindAsExpression, true},
		{"satisfies expression", ast.KindSatisfiesExpression, true},
		{"non-null expression", ast.KindNonNullExpression, true},
		{"type assertion", ast.KindTypeAssertionExpression, true},
		{"identifier", ast.KindIdentifier, false},
		{"function declaration", ast.KindFunctionDeclaration, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsWrapper(testCase.kind); got != testCase.want {
				t.Fatalf("IsWrapper(%v) = %v, want %v", testCase.kind, got, testCase.want)
			}
		})
	}
}
