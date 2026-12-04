package gosyntax

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type elseCase struct {
	name string
	body []string
	want []syntax.Else
}

func elseExitCases() []elseCase {
	return []elseCase{
		{
			name: "else return reports the return line",
			body: []string{"func f() {", "if true {", "} else {", "return", "}", "}"},
			want: []syntax.Else{
				{Line: 4, Exit: syntax.Exit{Line: 5, Kind: syntax.ExitReturn, Token: "return"}},
			},
		},
		{
			name: "else panic",
			body: []string{"func f() {", "if true {", "} else {", `panic("x")`, "}", "}"},
			want: []syntax.Else{
				{Line: 4, Exit: syntax.Exit{Line: 5, Kind: syntax.ExitPanic, Token: "panic"}},
			},
		},
		{
			name: "else loop",
			body: []string{"func f() {", "if true {", "} else {", "for {}", "}", "}"},
			want: []syntax.Else{
				{Line: 4, Exit: syntax.Exit{Line: 5, Kind: syntax.ExitLoop, Token: "for"}},
			},
		},
		{
			name: "else range",
			body: []string{
				"func f(xs []int) {",
				"if true {",
				"} else {",
				"for range xs {}",
				"}",
				"}",
			},
			want: []syntax.Else{
				{Line: 4, Exit: syntax.Exit{Line: 5, Kind: syntax.ExitLoop, Token: "for"}},
			},
		},
		{
			name: "else branch keeps the token",
			body: []string{
				"func f() {",
				"for {",
				"if true {",
				"} else {",
				"continue",
				"}",
				"}",
				"}",
			},
			want: []syntax.Else{
				{Line: 5, Exit: syntax.Exit{Line: 6, Kind: syntax.ExitBranch, Token: "continue"}},
			},
		},
		{
			name: "first exit after plain statements",
			body: []string{
				"func f() int {",
				"x := 1",
				"if true {",
				"} else {",
				"x++",
				"return x",
				"}",
				"return 0",
				"}",
			},
			want: []syntax.Else{
				{Line: 5, Exit: syntax.Exit{Line: 7, Kind: syntax.ExitReturn, Token: "return"}},
			},
		},
	}
}

func elseListedCases() []elseCase {
	return []elseCase{
		{
			name: "else without an exit",
			body: []string{"func f() {", "x := 0", "if x > 0 {", "} else {", "x++", "}", "}"},
			want: []syntax.Else{{Line: 5}},
		},
		{
			name: "else if has no exit",
			body: []string{"func f(x int) {", "if x > 0 {", "} else if x < 0 {", "}", "}"},
			want: []syntax.Else{{Line: 4}},
		},
		{
			name: "else in a case clause is listed without an exit",
			body: []string{
				"func f(x int) {",
				"switch x {",
				"case 1:",
				"if x > 0 {",
				"} else {",
				"return",
				"}",
				"}",
				"}",
			},
			want: []syntax.Else{{Line: 6}},
		},
		{
			name: "else in a closure is listed without an exit",
			body: []string{
				"func f() {",
				"_ = func() {",
				"if true {",
				"} else {",
				"return",
				"}",
				"}",
				"}",
			},
			want: []syntax.Else{{Line: 5}},
		},
	}
}

func TestElses(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(elseExitCases(), elseListedCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			content := "package x\n" + strings.Join(testCase.body, "\n") + "\n"
			got := summarizeSource(t, content, plainSource(), "example.com/app")
			if len(got.Elses) != len(testCase.want) {
				t.Fatalf("Elses = %+v, want %+v", got.Elses, testCase.want)
			}
			for idx, want := range testCase.want {
				if got.Elses[idx] != want {
					t.Fatalf("Elses[%d] = %+v, want %+v", idx, got.Elses[idx], want)
				}
			}
			if !got.Caps.Has(syntax.CapElseBodyExit) {
				t.Fatalf("Caps = %v, want else-body-exit", got.Caps.Names())
			}
		})
	}
}
