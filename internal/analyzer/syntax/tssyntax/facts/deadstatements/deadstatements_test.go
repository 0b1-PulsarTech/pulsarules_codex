package deadstatements

import (
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestLeaving(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		kind      ast.Kind
		wantKind  syntax.ExitKind
		wantToken string
	}{
		{
			name:      "return",
			kind:      ast.KindReturnStatement,
			wantKind:  syntax.ExitReturn,
			wantToken: "return",
		},
		{
			name:      "throw",
			kind:      ast.KindThrowStatement,
			wantKind:  syntax.ExitPanic,
			wantToken: "throw",
		},
		{
			name:      "break",
			kind:      ast.KindBreakStatement,
			wantKind:  syntax.ExitBranch,
			wantToken: "break",
		},
		{
			name:      "continue",
			kind:      ast.KindContinueStatement,
			wantKind:  syntax.ExitBranch,
			wantToken: "continue",
		},
		{name: "loop", kind: ast.KindForStatement},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			gotKind, gotToken := Leaving(testCase.kind)
			if gotKind != testCase.wantKind || gotToken != testCase.wantToken {
				t.Fatalf(
					"Leaving() = %q, %q, want %q, %q",
					gotKind, gotToken, testCase.wantKind, testCase.wantToken,
				)
			}
		})
	}
}
