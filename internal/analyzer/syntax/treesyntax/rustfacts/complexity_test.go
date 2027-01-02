package rustfacts

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func body(statements ...string) []string {
	return []string{"fn a() {", strings.Join(statements, "\n"), "}"}
}

func matchArms(count int) []string {
	arms := make([]string, 0, count+1)
	for arm := range count {
		arms = append(arms, fmt.Sprintf("%d => 1,", arm))
	}
	arms = append(arms, "_ => 0,")
	return body("match x {", strings.Join(arms, "\n"), "};")
}

func TestCollect_Complexity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []int
	}{
		{name: "straight line", lines: body("b();"), want: []int{1}},
		{name: "fifteen ifs", lines: body(strings.Repeat("if b {}\n", 15)), want: []int{16}},
		{name: "fourteen ifs", lines: body(strings.Repeat("if b {}\n", 14)), want: []int{15}},
		{name: "else if and else", lines: body("if b {} else if c {} else {}"), want: []int{3}},
		{name: "fifteen match arms and a wildcard", lines: matchArms(15), want: []int{16}},
		{
			name:  "a guard counts beside its arm",
			lines: body("match x { n if n > 1 => 1, _ => 0 };"),
			want:  []int{3},
		},
		{
			name:  "a guarded wildcard counts its guard",
			lines: body("match x { _ if y => 1, _ => 0 };"),
			want:  []int{2},
		},
		{name: "let chain", lines: body("if let Some(x) = a && b {}"), want: []int{3}},
		{
			name:  "while let chain of three",
			lines: body("while let Some(x) = a && b && c {}"),
			want:  []int{4},
		},
		{name: "boolean operators", lines: body("let z = a && b || c;"), want: []int{3}},
		{name: "double reference", lines: body("let z = &&c;"), want: []int{1}},
		{
			name:  "question marks",
			lines: body(strings.Repeat("b()?;\n", 20)),
			want:  []int{1},
		},
		{name: "let else", lines: body("let Some(x) = a else { return };"), want: []int{2}},
		{name: "loops", lines: body("for i in a {}", "while b {}", "loop {}"), want: []int{3}},
		{
			name:  "closure branches reach the outer function",
			lines: body("let b = |x| if x { 1 } else { 0 };"),
			want:  []int{2, 2},
		},
		{
			name:  "a nested fn counts alone",
			lines: body("fn b() { if c {} }"),
			want:  []int{1, 2},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			functions := collect(t, testCase.lines...).Functions
			got := make([]int, 0, len(functions))
			for _, fn := range functions {
				got = append(got, fn.Complexity)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("complexity %v, want %v", got, testCase.want)
			}
		})
	}
}
