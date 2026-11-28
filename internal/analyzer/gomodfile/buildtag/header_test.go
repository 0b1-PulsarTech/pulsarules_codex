package buildtag

import "testing"

func TestHeaderExpr(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		src      string
		wantExpr string
		wantLine int
	}{
		{"go build", "//go:build a && b\n\npackage x\n", "a && b", 1},
		{"after licence", "// c\n\n//go:build a\npackage x\n", "a", 3},
		{"bom", "\xef\xbb\xbf//go:build a\n", "a", 1},
		{"legacy", "// +build a b\n\npackage x\n", "a || b", 1},
		{"legacy lines anded", "// +build a\n// +build b\n", "a && b", 1},
		{"go build beats legacy", "//go:build a\n// +build b\n", "a", 1},
		{"block then constraint", "/* x\ny */\n//go:build a\n", "a", 3},
		{"constraint inside block", "/*\n//go:build a\n*/\npackage x\n", "", 0},
		{"unclosed block", "/*\n//go:build a\n", "", 0},
		{"two blocks on a line", "/* a */ /* b */ //go:build x\n", "x", 1},
		{"code first", "var x int\n//go:build a\n", "", 0},
		{"malformed go build", "//go:build (\n", "", 1},
		{"no constraint", "package x\n", "", 0},
		{"empty", "", "", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			expr, line := headerExpr(testCase.src)
			got := ""
			if expr != nil {
				got = expr.String()
			}
			if got != testCase.wantExpr || line != testCase.wantLine {
				t.Fatalf("headerExpr = %q, %d; want %q, %d",
					got, line, testCase.wantExpr, testCase.wantLine)
			}
		})
	}
}
