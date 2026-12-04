package controlflow

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type elseTestCase struct {
	name   string
	source string
	expect int
}

func elseCases() []elseTestCase {
	return []elseTestCase{
		{
			name:   "clean if",
			source: "package foo\nfunc f() { if true { return }; x := 1; _ = x }\n",
			expect: 0,
		},
		{
			name: "else return",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else {\n" +
				"		return\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else panic",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else {\n" +
				"		panic(\"x\")\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else for loop",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else {\n" +
				"		for i := 0; i < 10; i++ {}\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else break",
			source: "package foo\n" +
				"func f() {\n" +
				"	for i := 0; i < 10; i++ {\n" +
				"		if true {\n" +
				"		} else {\n" +
				"			break\n" +
				"		}\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else if no finding",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else if false {\n" +
				"		return\n" +
				"	}\n" +
				"}\n",
			expect: 0,
		},
	}
}

func TestExitMessage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		exit           syntax.Exit
		wantMessage    string
		wantSuggestion string
	}{
		{
			name:           "go panic",
			exit:           syntax.Exit{Kind: syntax.ExitPanic, Token: "panic"},
			wantMessage:    "else block contains panic; panic directly instead",
			wantSuggestion: "remove else and panic directly",
		},
		{
			name:           "throw names its own keyword",
			exit:           syntax.Exit{Kind: syntax.ExitPanic, Token: "throw"},
			wantMessage:    "else block contains throw; throw directly instead",
			wantSuggestion: "remove else and throw directly",
		},
		{
			name:           "branch token",
			exit:           syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"},
			wantMessage:    "else block contains continue statement",
			wantSuggestion: "restructure to avoid branch inside else",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			message, suggestion := exitMessage(testCase.exit)
			if message != testCase.wantMessage || suggestion != testCase.wantSuggestion {
				t.Fatalf("exitMessage = %q, %q; want %q, %q",
					message, suggestion, testCase.wantMessage, testCase.wantSuggestion)
			}
		})
	}
}

func TestBodyExitElses(t *testing.T) {
	t.Parallel()

	for _, testCase := range elseCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := goContext(t, testCase.source)
			file, _ := ctx.Syntax.Get("foo.go")
			got := bodyExitElses(ctx.ChangedFiles[0], file, NewAnalyzer().elseReporter)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.expect, got)
			}
		})
	}
}

func TestBodyExitElses_ReportsTheExitLine(t *testing.T) {
	t.Parallel()

	const syntheticElses = `package synthetic

func plain(a, b bool, items []int) int {
	if a {
	} else if b {
	} else {
		panic("x")
	}
	for range items {
		if a {
		} else {
			x := 1
			_ = x
			break
		}
	}
	if a {
		return 1
	} else {
		for range items {
		}
	}
	if b {
	} else {
		return 2
	}
	switch {
	case a:
		if b {
		} else {
			return 3
		}
	}
	_ = func() {
		if a {
		} else {
			return
		}
	}
	return 0
}

var hook = func(ok bool) {
	if ok {
	} else {
		return
	}
}
`

	ctx := goContext(t, syntheticElses)
	file, _ := ctx.Syntax.Get("foo.go")
	elses := bodyExitElses(ctx.ChangedFiles[0], file, NewAnalyzer().elseReporter)
	lines := make([]int, 0, len(elses))
	for _, placed := range elses {
		lines = append(lines, placed.hit.Line)
	}
	if want := []int{7, 14, 20, 25}; !slices.Equal(lines, want) {
		t.Fatalf("lines = %v, want %v", lines, want)
	}
}
